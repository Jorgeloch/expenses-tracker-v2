package config_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/config"
)

func setRequired(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/x")
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
}

func TestImportDefaults(t *testing.T) {
	setRequired(t)
	for _, k := range []string{"FATURAS_DIR", "FATURAS_CMD", "IMPORT_WORKERS", "IMPORT_QUEUE_SIZE", "IMPORT_TIMEOUT", "IMPORT_MAX_BYTES"} {
		t.Setenv(k, "")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	c := cfg.Imports
	if !slices.Equal(c.ParserCommand, []string{"uv", "run", "python"}) || c.Workers != 2 || c.QueueSize != 20 ||
		c.Timeout != time.Minute || c.MaxBytes != 10<<20 || !strings.HasSuffix(c.ParserDir, "scripts/faturas") {
		t.Errorf("defaults = %+v", c)
	}
}

func TestImportSettings(t *testing.T) {
	setRequired(t)
	t.Setenv("FATURAS_CMD", "python3  -X utf8")
	t.Setenv("IMPORT_WORKERS", "4")
	t.Setenv("IMPORT_TIMEOUT", "90s")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if c := cfg.Imports; !slices.Equal(c.ParserCommand, []string{"python3", "-X", "utf8"}) || c.Workers != 4 || c.Timeout != 90*time.Second {
		t.Errorf("settings = %+v", c)
	}

	for key, value := range map[string]string{"IMPORT_WORKERS": "0", "IMPORT_QUEUE_SIZE": "x", "IMPORT_TIMEOUT": "-1s", "IMPORT_MAX_BYTES": "0"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("%s=%s: err = %v", key, value, err)
			}
		})
	}
}
