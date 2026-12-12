package main

import (
	"testing"
)

func TestNormalizeBaseURL(t *testing.T) {
	ok := map[string]string{
		"http://192.168.0.100:8080":   "http://192.168.0.100:8080",
		"http://192.168.0.100:8080/":  "http://192.168.0.100:8080",
		"https://host.ts.net//":       "https://host.ts.net",
		" https://h.example/secret/ ": "https://h.example/secret", // リバースプロキシのパスプレフィックスは保持
		"https://h.example/a/b/":      "https://h.example/a/b",
	}
	for in, want := range ok {
		got, err := normalizeBaseURL(in)
		if err != nil || got != want {
			t.Errorf("normalizeBaseURL(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "localhost:8080", "ftp://h", "http://", "http://h?x=1", "http://h#frag", "http://user:pw@h", "://bad"} {
		if got, err := normalizeBaseURL(in); err == nil {
			t.Errorf("normalizeBaseURL(%q) = %q, want error", in, got)
		}
	}
}
