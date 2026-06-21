package main

import (
	"fmt"
	"net/url"
	"sync"
)

type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int // <--- Añadimos el nuevo campo
}

// newConfig ahora acepta maxConcurrency y maxPages de manera dinámica
func newConfig(rawBaseURL string, maxConcurrency, maxPages int) (*config, error) {
	parsedURL, err := url.Parse(rawBaseURL)
	if err != nil {
		return nil, err
	}

	return &config{
		pages:              make(map[string]PageData),
		baseURL:            parsedURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages, // <--- Inicializamos el límite
	}, nil
}

// addPageVisit permanece idéntico protegiendo el mapa
func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if _, exists := cfg.pages[normalizedURL]; exists {
		return false
	}

	cfg.pages[normalizedURL] = PageData{}
	return true
}

// PageData contiene la información consolidada extraída de una página web
type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

// extractPageData coordina las funciones previas para compilar todos los datos
// relevantes de la página en un solo struct.
func extractPageData(html, pageURL string) PageData {
	data := PageData{
		URL: pageURL,
	}

	// Parseamos la URL base. Si falla, algunas funciones de extracción
	// podrían no resolver URLs relativas correctamente, pero aun así extraemos lo que podamos.
	baseURL, err := url.Parse(pageURL)
	if err != nil {
		// Inicializamos un objeto url vacío para evitar panics por puntero nil
		baseURL = &url.URL{}
	}

	// Reutilizamos la lógica ya construida en los pasos anteriores
	data.Heading = getHeadingFromHTML(html)
	data.FirstParagraph = getFirstParagraphFromHTML(html)

	// Las funciones de enlaces e imágenes devuelven un error que manejamos de forma segura
	links, err := getURLsFromHTML(html, baseURL)
	if err == nil {
		data.OutgoingLinks = links
	}

	images, err := getImagesFromHTML(html, baseURL)
	if err == nil {
		data.ImageURLs = images
	}

	return data
}

// crawlPage ahora es un método de config. Maneja la concurrencia de forma nativa.
func (cfg *config) crawlPage(rawCurrentURL string) {
	// 🛑 VERIFICACIÓN DE LÍMITE DE PÁGINAS (Segura para Goroutines usando el Mutex)
	cfg.mu.Lock()
	currentLength := len(cfg.pages)
	cfg.mu.Unlock()

	if currentLength >= cfg.maxPages {
		return // Salimos inmediatamente si ya alcanzamos el límite
	}

	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error parsing current URL %s: %v\n", rawCurrentURL, err)
		return
	}

	// 1. Validar mismo dominio
	if cfg.baseURL.Hostname() != currentURL.Hostname() {
		return
	}

	// 2. Normalizar URL
	normalized, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error normalizing URL %s: %v\n", rawCurrentURL, err)
		return
	}

	// 3. Registrar visita de forma concurrente
	isFirst := cfg.addPageVisit(normalized)
	if !isFirst {
		return
	}

	// --- Control de Concurrencia (Semáforo) ---
	cfg.concurrencyControl <- struct{}{}

	// Imprime una línea cada vez que rastrea una página
	fmt.Printf("Crawling: %s\n", rawCurrentURL)
	html, err := getHTML(rawCurrentURL)

	<-cfg.concurrencyControl

	if err != nil {
		fmt.Printf("Error getting HTML from %s: %v\n", rawCurrentURL, err)
		return
	}

	// 4. Extraer datos y guardarlos de forma segura
	pageData := extractPageData(html, rawCurrentURL)

	cfg.mu.Lock()
	cfg.pages[normalized] = pageData
	cfg.mu.Unlock()

	// 5. Rastrear recursivamente los enlaces salientes
	for _, foundURL := range pageData.OutgoingLinks {
		cfg.wg.Add(1)

		go func(u string) {
			defer cfg.wg.Done()
			cfg.crawlPage(u)
		}(foundURL)
	}
}
