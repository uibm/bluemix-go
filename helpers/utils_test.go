package helpers

import "testing"

func TestGetFullURL(t *testing.T) {
	tests := []struct {
		name     string
		base     string
		path     string
		expected string
	}{
		{
			name:     "empty base returns path",
			base:     "",
			path:     "/api/test",
			expected: "/api/test",
		},
		{
			name:     "base with path",
			base:     "https://api.example.com",
			path:     "/v1/resources",
			expected: "https://api.example.com/v1/resources",
		},
		{
			name:     "path without leading slash",
			base:     "https://api.example.com",
			path:     "v1/resources",
			expected: "https://api.example.com/v1/resources",
		},
		{
			name:     "empty path",
			base:     "https://api.example.com",
			path:     "",
			expected: "https://api.example.com/",
		},
		{
			name:     "path with double slashes",
			base:     "https://api.example.com",
			path:     "//v1//resources",
			expected: "https://api.example.com/v1/resources",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetFullURL(tt.base, tt.path)
			if result != tt.expected {
				t.Errorf("GetFullURL(%q, %q) = %q, want %q", tt.base, tt.path, result, tt.expected)
			}
		})
	}
}

func TestCleanPath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty path returns root",
			input:    "",
			expected: "/",
		},
		{
			name:     "path with leading slash",
			input:    "/api/test",
			expected: "/api/test",
		},
		{
			name:     "path without leading slash",
			input:    "api/test",
			expected: "/api/test",
		},
		{
			name:     "path with double slashes",
			input:    "//api//test",
			expected: "/api/test",
		},
		{
			name:     "path with trailing slash",
			input:    "/api/test/",
			expected: "/api/test",
		},
		{
			name:     "path with dot segments",
			input:    "/api/../test",
			expected: "/test",
		},
		{
			name:     "root path",
			input:    "/",
			expected: "/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CleanPath(tt.input)
			if result != tt.expected {
				t.Errorf("CleanPath(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
