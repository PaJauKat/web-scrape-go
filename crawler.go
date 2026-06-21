package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// normalizeURL toma una cadena de texto que representa una URL,
// elimina el esquema (http/https), formatea el host a minúsculas,
// y remueve barras diagonales finales innecesarias.
func normalizeURL(inputURL string) (string, error) {
	parsedURL, err := url.Parse(inputURL)
	if err != nil {
		return "", fmt.Errorf("could not parse URL: %w", err)
	}

	// Combinamos el host (en minúsculas) con la ruta
	host := strings.ToLower(parsedURL.Host)
	path := parsedURL.Path

	fullPath := host + path

	// Eliminamos la barra diagonal final si existe (ej. "blog/" -> "blog")
	fullPath = strings.TrimSuffix(fullPath, "/")

	return fullPath, nil
}


// getHeadingFromHTML busca una etiqueta <h1> y devuelve su contenido.
// Si no existe, busca una etiqueta <h2> como alternativa (fallback).
// Devuelve un string vacío si ninguna está presente.
func getHeadingFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	// Intentar encontrar el h1
	h1Selection := doc.Find("h1")
	if h1Selection.Length() > 0 {
		return strings.TrimSpace(h1Selection.First().Text())
	}

	// Fallback al h2
	h2Selection := doc.Find("h2")
	if h2Selection.Length() > 0 {
		return strings.TrimSpace(h2Selection.First().Text())
	}

	return ""
}

// getFirstParagraphFromHTML busca el primer párrafo <p> dentro de la etiqueta <main>.
// Si <main> no existe o no tiene párrafos, hace un fallback al primer <p> global de la página.
func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	// Prioridad: Buscar el primer <p> dentro de <main>
	mainPSelection := doc.Find("main p")
	if mainPSelection.Length() > 0 {
		return strings.TrimSpace(mainPSelection.First().Text())
	}

	// Fallback: Buscar el primer <p> en cualquier parte del documento
	globalPSelection := doc.Find("p")
	if globalPSelection.Length() > 0 {
		return strings.TrimSpace(globalPSelection.First().Text())
	}

	return ""
}


// getURLsFromHTML extrae todos los enlaces de las etiquetas <a> y resuelve las URLs relativas.
func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	var urls []string

	// Buscamos todas las etiquetas 'a' que tengan un atributo 'href'
	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists {
			// Parse resuelve automáticamente URLs relativas si se basa en la baseURL
			parsedURL, err := baseURL.Parse(href)
			if err == nil {
				urls = append(urls, parsedURL.String())
			}
		}
	})

	return urls, nil
}

// getImagesFromHTML extrae todas las URLs de las imágenes <img> y resuelve las relativas.
func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	var imageUrls []string

	// Buscamos todas las etiquetas 'img' que tengan un atributo 'src'
	doc.Find("img[src]").Each(func(_ int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if exists {
			parsedURL, err := baseURL.Parse(src)
			if err == nil {
				imageUrls = append(imageUrls, parsedURL.String())
			}
		}
	})

	return imageUrls, nil
}


