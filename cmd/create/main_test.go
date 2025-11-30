package main

import (
	"testing"
)

func TestGenerateShortCode(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{"simple url", "https://example.com"},
		{"url with path", "https://example.com/path/to/page"},
		{"url with query", "https://example.com?foo=bar"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code := generateShortCode(tt.url)

			// Check length
			if len(code) != 7 {
				t.Errorf("generateShortCode() length = %d, want 7", len(code))
			}

			// Check it's hex characters
			for _, c := range code {
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
					t.Errorf("generateShortCode() contains non-hex char: %c", c)
				}
			}
		})
	}
}

func TestGenerateShortCodeUnique(t *testing.T) {
	url := "https://example.com"
	code1 := generateShortCode(url)
	code2 := generateShortCode(url)

	// Different calls should produce different codes (due to timestamp)
	if code1 == code2 {
		t.Error("generateShortCode() should produce unique codes")
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name  string
		url   string
		valid bool
	}{
		{"valid https", "https://example.com", true},
		{"valid http", "http://example.com", true},
		{"valid with path", "https://example.com/path", true},
		{"valid with query", "https://example.com?q=1", true},
		{"invalid no scheme", "example.com", false},
		{"invalid ftp", "ftp://example.com", false},
		{"invalid empty", "", false},
		{"invalid text", "not a url", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidURL(tt.url); got != tt.valid {
				t.Errorf("isValidURL(%q) = %v, want %v", tt.url, got, tt.valid)
			}
		})
	}
}

