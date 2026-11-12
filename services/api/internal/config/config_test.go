package config

import (
	"net/url"
	"testing"
)

func TestPostgresURLEscapesCredentialsAndSupportsIPv6(t *testing.T) {
	t.Setenv("POSTGRES_URL", "")
	t.Setenv("POSTGRES_HOST", "::1")
	t.Setenv("POSTGRES_PORT", "5432")
	t.Setenv("POSTGRES_DB", "school erp")
	t.Setenv("POSTGRES_USER", "school@admin")
	t.Setenv("POSTGRES_PASSWORD", "p@ss:/word")
	t.Setenv("POSTGRES_SSLMODE", "require")

	parsed, err := url.Parse(postgresURL())
	if err != nil {
		t.Fatal(err)
	}
	password, ok := parsed.User.Password()
	if !ok || parsed.User.Username() != "school@admin" || password != "p@ss:/word" {
		t.Fatalf("credentials were not preserved")
	}
	if parsed.Hostname() != "::1" || parsed.Port() != "5432" || parsed.Path != "/school erp" || parsed.Query().Get("sslmode") != "require" {
		t.Fatalf("unexpected connection URL: %s", parsed.Redacted())
	}
}
