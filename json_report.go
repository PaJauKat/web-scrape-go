package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// writeJSONReport toma el mapa de páginas rastreadas, lo ordena alfabéticamente por su URL
// normalizada, lo transforma a JSON formateado y lo escribe en un archivo de disco.
func writeJSONReport(pages map[string]PageData, filename string) error {
	// 1. Extraer las llaves (URLs normalizadas) para poder ordenarlas
	keys := make([]string, 0, len(pages))
	for k := range pages {
		keys = append(keys, k)
	}

	// 2. Ordenar las llaves de forma alfabética (salida determinista)
	sort.Strings(keys)

	// 3. Construir el slice de PageData siguiendo el orden de las llaves ordenadas
	sortedPages := make([]PageData, 0, len(pages))
	for _, k := range keys {
		sortedPages = append(sortedPages, pages[k])
	}

	// 4. Transformar el slice a formato JSON con sangría (indentación de 2 espacios)
	jsonData, err := json.MarshalIndent(sortedPages, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling JSON: %w", err)
	}

	// 5. Escribir los bytes del JSON en el disco con permisos estándar de lectura/escritura (0644)
	err = os.WriteFile(filename, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("error writing JSON file to disk: %w", err)
	}

	return nil
}