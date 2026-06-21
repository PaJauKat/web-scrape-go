package main

import (
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		expected string
	}{
		{
			name:     "remove https scheme",
			inputURL: "https://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove http scheme",
			inputURL: "http://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove trailing slash",
			inputURL: "https://www.boot.dev/blog/path/",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "lowercase capital letters in host",
			inputURL: "https://WWW.BOOT.DEV/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "handle subdomains correctly",
			inputURL: "https://blog.boot.dev/posts/",
			expected: "blog.boot.dev/posts",
		},
		{
			name:     "ignore query parameters if they exist",
			inputURL: "https://www.boot.dev/blog/path?search=golang&sort=recent",
			expected: "www.boot.dev/blog/path",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL:\n  expected: %v\n  actual:   %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}