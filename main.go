package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/xuri/excelize/v2"
)

type Configuracion struct {
	ArchivoOrigen string              `json:"archivo_origen"`
	ColumnaBase   int                 `json:"columna_base"`
	HojaDatos     string              `json:"hoja_datos"`
	Fecha         string              `json:"fecha"`
	Plantilla     string              `json:"plantilla"`
	DictGrupos    map[string][]string `json:"dict_grupos"`
}

func copiarArchivo(origen, destino string) error {
	in, err := os.Open(origen)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(destino)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func procesarArchivo(cfg Configuracion, df [][]string, rutaDestino string, wg *sync.WaitGroup) {
	defer wg.Done()

	if err := copiarArchivo(cfg.Plantilla, rutaDestino); err != nil {
		fmt.Printf("❌ Error copiando plantilla %s: %v\n", filepath.Base(rutaDestino), err)
		return
	}

	f, err := excelize.OpenFile(rutaDestino)
	if err != nil {
		fmt.Printf("❌ Error abriendo %s: %v\n", filepath.Base(rutaDestino), err)
		return
	}
	defer f.Close()

	sw, err := f.NewStreamWriter(cfg.HojaDatos)
	if err != nil {
		fmt.Printf("❌ Error creando StreamWriter en %s: %v\n", filepath.Base(rutaDestino), err)
		return
	}

	for i, fila := range df {
		filaInterface := make([]interface{}, len(fila))
		for j, valor := range fila {
			filaInterface[j] = valor
		}

		celdaInicio, _ := excelize.CoordinatesToCellName(1, i+2)

		if err := sw.SetRow(celdaInicio, filaInterface); err != nil {
			fmt.Printf("❌ Error escribiendo fila %d en %s: %v\n", i+2, filepath.Base(rutaDestino), err)
			return
		}
	}

	if err := sw.Flush(); err != nil {
		fmt.Printf("❌ Error haciendo Flush en %s: %v\n", filepath.Base(rutaDestino), err)
		return
	}

	if err := f.Save(); err != nil {
		fmt.Printf("❌ Error guardando %s: %v\n", filepath.Base(rutaDestino), err)
		return
	}

	fmt.Printf("✅ Archivo generado (Optimizado en velocidad): %s\n", filepath.Base(rutaDestino))
}

func cargarConfiguracion(ruta string) (Configuracion, error) {
	var cfg Configuracion
	bytes, err := os.ReadFile(ruta)
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal(bytes, &cfg)
	return cfg, err
}

func main() {
	inicio := time.Now()

	fmt.Println("⚙️ Cargando configuración desde config.json...")
	cfg, err := cargarConfiguracion("config.json")
	if err != nil {
		fmt.Printf("❌ Error al cargar config.json: %v\n", err)
		fmt.Println("Presiona Enter para salir...")
		bufio.NewReader(os.Stdin).ReadBytes('\n')
		return
	}

	rutaBase := filepath.Join("excel_filtrados", "grupos", cfg.Fecha)
	if err := os.MkdirAll(rutaBase, os.ModePerm); err != nil {
		fmt.Printf("❌ Error creando directorios: %v\n", err)
		return
	}

	fmt.Println("🚀 Cargando datos de forma eficiente...")

	fOrigen, err := excelize.OpenFile(cfg.ArchivoOrigen)
	if err != nil {
		fmt.Printf("❌ Error abriendo archivo origen: %v\n", err)
		return
	}
	defer fOrigen.Close()

	rows, err := fOrigen.Rows(cfg.HojaDatos)
	if err != nil {
		fmt.Printf("❌ Error obteniendo iterador de filas: %v\n", err)
		return
	}
	defer rows.Close()

	mapaGrupos := make(map[string]string)
	for nombre, valores := range cfg.DictGrupos {
		for _, v := range valores {
			mapaGrupos[v] = nombre
		}
	}

	grupos := make(map[string][][]string)
	var otros [][]string

	esEncabezado := true

	for rows.Next() {
		fila, err := rows.Columns()
		if err != nil {
			continue
		}

		if esEncabezado {
			esEncabezado = false
			continue
		}

		filaCopia := make([]string, len(fila))
		copy(filaCopia, fila)

		if len(fila) <= cfg.ColumnaBase {
			otros = append(otros, filaCopia)
			continue
		}

		valor := strings.TrimSpace(fila[cfg.ColumnaBase])
		if valor == "" {
			otros = append(otros, filaCopia)
			continue
		}

		if nombreGrupo, ok := mapaGrupos[valor]; ok {
			grupos[nombreGrupo] = append(grupos[nombreGrupo], filaCopia)
		} else {
			otros = append(otros, filaCopia)
		}
	}

	var wg sync.WaitGroup

	for nombre, df := range grupos {
		ruta := filepath.Join(rutaBase, fmt.Sprintf("%s %s.xlsx", nombre, cfg.Fecha))
		wg.Add(1)
		go procesarArchivo(cfg, df, ruta, &wg)
	}

	if len(otros) > 0 {
		ruta := filepath.Join(rutaBase, fmt.Sprintf("OTROS %s.xlsx", cfg.Fecha))
		wg.Add(1)
		go procesarArchivo(cfg, otros, ruta, &wg)
	}

	wg.Wait()

	fmt.Printf("\n✨ Proceso terminado en %.2f segundos.\n", time.Since(inicio).Seconds())
	fmt.Println("Presiona Enter para salir...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}