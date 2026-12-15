package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	if _, err := loadConfig(file); !os.IsNotExist(err) {
		t.Fatalf("missing config: %v", err)
	}
	const valid = `{"endpoint":"https://bucket.example.com","secretId":"id","secretKey":"test-secret"}`
	for _, data := range []string{`{`, `{}`, strings.Replace(valid, "https:", "http:", 1), strings.Replace(valid, "test-secret", " ", 1), strings.Replace(valid, `"id"`, `""`, 1)} {
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadConfig(file); err == nil || strings.Contains(err.Error(), "test-secret") {
			t.Fatalf("invalid config: %v", err)
		}
	}
	for _, token := range []string{"", "temporary"} {
		data := valid
		if token != "" {
			data = strings.TrimSuffix(data, "}") + `,"token":"temporary"}`
		}
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := loadConfig(file)
		if err != nil || cfg.Token != token || cfg.SecretID != "id" || cfg.SecretKey != "test-secret" {
			t.Fatalf("config mismatch: %v", err)
		}
	}
}
