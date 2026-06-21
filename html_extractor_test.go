package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetURLsFromHTML(t *testing.T) {
	baseURL, _ := url.Parse("https://crawler-test.com")

	tests := []struct {
		name     string
		htmlBody string
		expected []string
	}{
		{
			name:     "Absolute URL extraction",
			htmlBody: `<html><body><a href="https://crawler-test.com/about">About</a></body></html>`,
			expected: []string{"https://crawler-test.com/about"},
		},
		{
			name:     "Relative URL conversion to absolute",
			htmlBody: `<html><body><a href="/blog/post-1">Post 1</a></body></html>`,
			expected: []string{"https://crawler-test.com/blog/post-1"},
		},
		{
			name: "Multiple links mixed",
			htmlBody: `<html><body>
				<a href="/relative">Link 1</a>
				<a href="https://otherdomain.com/page">Link 2</a>
			</body></html>`,
			expected: []string{"https://crawler-test.com/relative", "https://otherdomain.com/page"},
		},
		{
			name:     "No links present or missing href attribute",
			htmlBody: `<html><body><a>Empty link</a><div>No links here</div></body></html>`,
			expected: nil, // o un slice vacío []string(nil)
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getURLsFromHTML(tc.htmlBody, baseURL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("FAIL '%s':\n  expected: %v\n  actual:   %v", tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	baseURL, _ := url.Parse("https://crawler-test.com")

	tests := []struct {
		name     string
		htmlBody string
		expected []string
	}{
		{
			name:     "Relative image src conversion",
			htmlBody: `<html><body><img src="/assets/logo.png" alt="Logo"></body></html>`,
			expected: []string{"https://crawler-test.com/assets/logo.png"},
		},
		{
			name:     "Absolute image src extraction",
			htmlBody: `<html><body><img src="https://cdn.com/avatar.jpg"></body></html>`,
			expected: []string{"https://cdn.com/avatar.jpg"},
		},
		{
			name: "Multiple images and missing src attribute handles smoothly",
			htmlBody: `<html><body>
				<img src="/img1.jpeg">
				<img alt="broken image without src">
				<img src="https://cdn.com/img2.png">
			</body></html>`,
			expected: []string{"https://crawler-test.com/img1.jpeg", "https://cdn.com/img2.png"},
		},
		{
			name:     "No images found",
			htmlBody: `<html><body><p>Just text, no images here</p></body></html>`,
			expected: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getImagesFromHTML(tc.htmlBody, baseURL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("FAIL '%s':\n  expected: %v\n  actual:   %v", tc.name, tc.expected, actual)
			}
		})
	}
}