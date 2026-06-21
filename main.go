package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	numArgs := len(os.Args) - 1

	if numArgs < 3 {
		fmt.Println("not enough arguments provided")
		fmt.Println("usage: go run . <URL> <maxConcurrency> <maxPages>")
		os.Exit(1)
	}

	if numArgs > 3 {
		fmt.Println("too many arguments provided")
		fmt.Println("usage: go run . <URL> <maxConcurrency> <maxPages>")
		os.Exit(1)
	}

	rawBaseURL := os.Args[1]
	
	maxConcurrency, err := strconv.Atoi(os.Args[2])
	if err != nil || maxConcurrency <= 0 {
		fmt.Println("Error: maxConcurrency must be a valid positive integer")
		os.Exit(1)
	}

	maxPages, err := strconv.Atoi(os.Args[3])
	if err != nil || maxPages <= 0 {
		fmt.Println("Error: maxPages must be a valid positive integer")
		os.Exit(1)
	}

	fmt.Printf("starting crawl of: %s with concurrency %d and limit of %d pages\n", rawBaseURL, maxConcurrency, maxPages)
	fmt.Println("--------------------------------------------")

	cfg, err := newConfig(rawBaseURL, maxConcurrency, maxPages)
	if err != nil {
		fmt.Printf("Error initializing configuration: %v\n", err)
		os.Exit(1)
	}

	startTime := time.Now()

	cfg.wg.Add(1)
	go func() {
		defer cfg.wg.Done()
		cfg.crawlPage(rawBaseURL)
	}()

	cfg.wg.Wait()

	duration := time.Since(startTime)

	fmt.Println("--------------------------------------------")
	fmt.Printf("Crawl complete! Total time taken: %s\n", duration)
	fmt.Println("--------------------------------------------")
	fmt.Println("Results Report (Console):")
	
	for normalizedURL, data := range cfg.pages {
		fmt.Printf("\n- Page Crawled: %s\n", normalizedURL)
		fmt.Printf("  Heading Found:    %s\n", data.Heading)
		fmt.Printf("  Outgoing Links:   %d\n", len(data.OutgoingLinks))
	}

	// 💾 GUARDAR EL REPORTE EN FORMATO JSON
	fmt.Println("\n--------------------------------------------")
	fmt.Println("Writing results to report.json...")
	
	outputFilename := "report.json"
	err = writeJSONReport(cfg.pages, outputFilename)
	if err != nil {
		fmt.Printf("Error saving JSON report: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Success! Report saved cleanly to %s\n", outputFilename)
}
	

// getHTML realiza una petición HTTP GET a la URL provista, valida que la respuesta
// sea de tipo text/html y que el código de estado sea exitoso, retornando el HTML completo.
func getHTML(rawURL string) (string, error) {
	// Es buena práctica configurar un timeout en el cliente para no quedar bloqueados indefinidamente
	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	// Creamos la petición HTTP de tipo GET
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("could not create request: %w", err)
	}

	// Configuramos el encabezado User-Agent para identificarnos ante el servidor
	req.Header.Set("User-Agent", "BootCrawler/1.0")

	// Ejecutamos la petición
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("network error: %w", err)
	}
	// Aseguramos cerrar el cuerpo de la respuesta para liberar recursos de red
	defer resp.Body.Close()

	// 1. Validar códigos de estado erróneos (400 o superior)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP error status code: %d %s", resp.StatusCode, resp.Status)
	}

	// 2. Validar que el Content-Type empiece con "text/html" 
	// (puede venir acompañado de codificaciones como "text/html; charset=utf-8")
	contentType := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "text/html") {
		return "", fmt.Errorf("invalid content-type: expected 'text/html', got '%s'", contentType)
	}

	// 3. Leer todo el contenido binario del cuerpo de la respuesta
	htmlBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("could not read response body: %w", err)
	}

	return string(htmlBytes), nil
}


// crawlPage recorre recursivamente las páginas de un sitio web dentro del mismo dominio.
func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	// 1. Validar que estemos en el mismo dominio
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("Error parsing base URL %s: %v\n", rawBaseURL, err)
		return
	}

	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error parsing current URL %s: %v\n", rawCurrentURL, err)
		return
	}

	// Comparamos los hostnames (ej: "boot.dev" vs "blog.boot.dev" o dominios externos)
	if baseURL.Hostname() != currentURL.Hostname() {
		return
	}

	// 2. Obtener la versión normalizada de la URL actual
	normalized, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error normalizing URL %s: %v\n", rawCurrentURL, err)
		return
	}

	// 3 & 4. Verificar si ya visitamos la página o registrar la primera visita
	if count, exists := pages[normalized]; exists {
		pages[normalized] = count + 1
		return // Ya fue rascada/crawleada, terminamos con esta rama recursiva
	}
	
	// Es la primera vez que la vemos, la marcamos con 1 e iniciamos su rastreo
	pages[normalized] = 1

	// 5. Obtener el HTML e imprimir el progreso en tiempo real
	fmt.Printf("Crawling: %s\n", rawCurrentURL)
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error getting HTML from %s: %v\n", rawCurrentURL, err)
		return
	}

	// 6. Obtener todas las URLs dentro del cuerpo HTML de la página actual
	urls, err := getURLsFromHTML(html, baseURL)
	if err != nil {
		fmt.Printf("Error extracting URLs from %s: %v\n", rawCurrentURL, err)
		return
	}

	// 7. Rastrear recursivamente cada URL encontrada en esta página
	for _, foundURL := range urls {
		crawlPage(rawBaseURL, foundURL, pages)
	}
}