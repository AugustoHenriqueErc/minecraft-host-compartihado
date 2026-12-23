package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	for _, tc := range []struct {
		body  string
		valid bool
	}{
		{"# Preferências\n[logging]\nlevel = \"debug\" # diagnóstico\ncompress = false", true},
		{"[logging]\nretention_days = 0", false}, {"[logging", false},
	} {
		if err := os.WriteFile(path, []byte(tc.body), 0600); err != nil {
			t.Fatal(err)
		}
		c, err := Load(path)
		if (err == nil) != tc.valid {
			t.Fatalf("%q: %v", tc.body, err)
		}
		if tc.valid && c.Logging != (Logging{"debug", 10, 200, 14, false}) {
			t.Fatal(c)
		}
	}
}
