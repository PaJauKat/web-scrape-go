package main

import "testing"

func TestGetHeadingFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name:     "Returns h1 content when present",
			html:     "<html><body><h1>Test Title</h1></body></html>",
			expected: "Test Title",
		},
		{
			name:     "Fallback to h2 when h1 is missing",
			html:     "<html><body><h2>Subheading Title</h2></body></html>",
			expected: "Subheading Title",
		},
		{
			name:     "Returns h1 even if h2 is also present",
			html:     "<html><body><h1>Main Heading</h1><h2>Secondary</h2></body></html>",
			expected: "Main Heading",
		},
		{
			name:     "Returns empty string if neither h1 nor h2 exist",
			html:     "<html><body><div>Just a div</div></body></html>",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getHeadingFromHTML(tc.html)
			if actual != tc.expected {
				t.Errorf("FAIL '%s': expected %q, got %q", tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name: "Prioritizes first paragraph inside main tag",
			html: `<html><body>
				<p>Outside paragraph.</p>
				<main>
					<p>Main paragraph.</p>
					<p>Second main paragraph.</p>
				</main>
			</body></html>`,
			expected: "Main paragraph.",
		},
		{
			name: "Fallback to global paragraph if main tag has no paragraphs",
			html: `<html><body>
				<p>Global paragraph.</p>
				<main>
					<div>No paragraphs here</div>
				</main>
			</body></html>`,
			expected: "Global paragraph.",
		},
		{
			name: "Fallback to global paragraph if main tag is entirely missing",
			html: `<html><body>
				<div>
					<p>Just a standard paragraph.</p>
				</div>
			</body></html>`,
			expected: "Just a standard paragraph.",
		},
		{
			name:     "Returns empty string if no paragraphs exist",
			html:     "<html><body><main></main></body></html>",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.html)
			if actual != tc.expected {
				t.Errorf("FAIL '%s': expected %q, got %q", tc.name, tc.expected, actual)
			}
		})
	}
}