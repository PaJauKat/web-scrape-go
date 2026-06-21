package main

import (
	"reflect"
	"testing"
)

func TestExtractPageData(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		pageURL  string
		expected PageData
	}{
		{
			name: "Happy path: Full extraction with relative paths",
			html: `<html><body>
				<h1>Test Title</h1>
				<main><p>This is the first paragraph.</p></main>
				<a href="/link1">Link 1</a>
				<img src="/image1.jpg" alt="Image 1">
			</body></html>`,
			pageURL: "https://crawler-test.com",
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "Test Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://crawler-test.com/link1"},
				ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
			},
		},
		{
			name:     "Empty or missing elements",
			html:     `<html><body><div>No headings, no paragraphs, no links</div></body></html>`,
			pageURL:  "https://example.com",
			expected: PageData{
				URL:            "https://example.com",
				Heading:        "",
				FirstParagraph: "",
				OutgoingLinks:  nil,
				ImageURLs:      nil,
			},
		},
		{
			name: "Subdomain and subpath base URL resolution",
			html: `<html><body>
				<h2>Fallback Heading</h2>
				<p>Global text.</p>
				<a href="about">Relative link without slash</a>
				<img src="https://external.cdn/logo.png">
			</body></html>`,
			pageURL: "https://blog.mysite.com/news/",
			expected: PageData{
				URL:            "https://blog.mysite.com/news/",
				Heading:        "Fallback Heading",
				FirstParagraph: "Global text.",
				OutgoingLinks:  []string{"https://blog.mysite.com/news/about"},
				ImageURLs:      []string{"https://external.cdn/logo.png"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.html, tc.pageURL)
			
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("FAIL '%s':\n  expected: %+v\n  actual:   %+v", tc.name, tc.expected, actual)
			}
		})
	}
}