package configs

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "")
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected an error for missing DATABASE_URL")
	}

	t.Setenv("DATABASE_URL", "postgres://localhost/example")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != "127.0.0.1:8080" || cfg.HTTP.ShutdownTimeout != 5*time.Second {
		t.Fatalf("unexpected defaults: %+v", cfg.HTTP)
	}

	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "2s")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != ":9090" || cfg.HTTP.ShutdownTimeout != 2*time.Second {
		t.Fatalf("unexpected overrides: %+v", cfg.HTTP)
	}

	for _, value := range []string{"0s", "-1s", "invalid"} {
		t.Setenv("HTTP_SHUTDOWN_TIMEOUT", value)
		if _, err := Load(); err == nil {
			t.Errorf("expected an error for %q", value)
		}
	}
}
