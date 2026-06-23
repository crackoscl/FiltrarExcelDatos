package main

import (
    "bufio"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"
    "sync"
    "time"

    "github.com/xuri/excelize/v2"
)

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

func procesarArchivo(df [][]string, rutaDestino string, wg *sync.WaitGroup) {
	defer wg.Done()

	if err := copiarArchivo(plantilla, rutaDestino); err != nil {
		fmt.Printf("❌ Error copiando plantilla %s: %v\n", filepath.Base(rutaDestino), err)
		return
	}

	f, err := excelize.OpenFile(rutaDestino)
	if err != nil {
		fmt.Printf("❌ Error abriendo %s: %v\n", filepath.Base(rutaDestino), err)
		return
	}
	defer f.Close()

	sw, err := f.NewStreamWriter(hojaDatos)
	if err != nil {
		fmt.Printf("❌ Error creando StreamWriter en %s: %v\n", filepath.Base(rutaDestino), err)
		return
	}

	for i, fila := range df {
		celda, _ := excelize.CoordinatesToCellName(1, i+2) 
		
		row := make([]interface{}, len(fila))
		for j := range fila {
			row[j] = fila[j]
		}

		if err := sw.SetRow(celda, row); err != nil {
			fmt.Printf("❌ Error seteando fila en flujo %s: %v\n", filepath.Base(rutaDestino), err)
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

	fmt.Printf("✅ Archivo generado (Optimizado): %s\n", filepath.Base(rutaDestino))
}

func main() {
    inicio := time.Now()

    rutaBase := filepath.Join("excel_filtrados", "grupos", fecha)
    if err := os.MkdirAll(rutaBase, os.ModePerm); err != nil {
        fmt.Printf("❌ Error creando directorios: %v\n", err)
        return
    }

    fmt.Println("🚀 Cargando datos de forma eficiente...")

    fOrigen, err := excelize.OpenFile(archivoOrigen)
    if err != nil {
        fmt.Printf("❌ Error abriendo archivo origen: %v\n", err)
        return
    }
    defer fOrigen.Close()

    rows, err := fOrigen.Rows(hojaDatos)
    if err != nil {
        fmt.Printf("❌ Error obteniendo iterador de filas: %v\n", err)
        return
    }
    defer rows.Close()

    mapaGrupos := make(map[string]string)
    for nombre, valores := range dictGrupos {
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

        if len(fila) <= columnaBase {
            continue
        }

        valor := strings.TrimSpace(fila[columnaBase])
        if valor == "" {
            continue
        }

        filaCopia := make([]string, len(fila))
        copy(filaCopia, fila)

        if nombreGrupo, ok := mapaGrupos[valor]; ok {
            grupos[nombreGrupo] = append(grupos[nombreGrupo], filaCopia)
        } else {
            otros = append(otros, filaCopia)
        }
    }

    var wg sync.WaitGroup

    for nombre, df := range grupos {
        ruta := filepath.Join(rutaBase, fmt.Sprintf("%s %s.xlsx", nombre, fecha))
        wg.Add(1)
        go procesarArchivo(df, ruta, &wg)
    }

    if len(otros) > 0 {
        ruta := filepath.Join(rutaBase, fmt.Sprintf("OTROS %s.xlsx", fecha))
        wg.Add(1)
        go procesarArchivo(otros, ruta, &wg)
    }

    wg.Wait()

    fmt.Printf("\n✨ Proceso terminado en %.2f segundos.\n", time.Since(inicio).Seconds())
    fmt.Println("Presiona Enter para salir...")
    bufio.NewReader(os.Stdin).ReadBytes('\n')
}