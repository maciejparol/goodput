package config

import (
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const hash = "pbkdf2-sha256:1:MDEyMzQ1Njc4OWFiY2RlZg:YbpH4MTVriL1J0gKQnQQxyQwQcvFOwk4v2eQkU0Lbag"

func load(env map[string]string) (Config, error) {
	return Load(func(name string) string { return env[name] })
}

func TestLoadDefaults(t *testing.T) {
	got, err := load(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Address:    ":8080",
		Database:   "/data/goodput.db",
		MaxStreams: 50,
		ChartDays:  30,
		Username:   "admin",
		LogLevel:   slog.LevelInfo,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLoadTrustedProxies(t *testing.T) {
	got, err := load(map[string]string{"GOODPUT_TRUSTED_PROXIES": "10.1.2.3/8, 192.168.1.5,fd00::/8"})
	if err != nil {
		t.Fatal(err)
	}
	want := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("192.168.1.5/32"),
		netip.MustParsePrefix("fd00::/8"),
	}
	if !reflect.DeepEqual(got.TrustedProxies, want) {
		t.Errorf("got %v, want %v", got.TrustedProxies, want)
	}
}

func TestLoadPasswordHash(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hash")
	if err := os.WriteFile(file, []byte(hash+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{
		"GOODPUT_PASSWORD_HASH": hash, "GOODPUT_PASSWORD_HASH_FILE": file,
	} {
		got, err := load(map[string]string{name: value})
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if got.PasswordHash.String() != hash {
			t.Errorf("%s: got %q", name, got.PasswordHash)
		}
	}
}

func TestLoadRefusesAPlainPassword(t *testing.T) {
	_, err := load(map[string]string{"GOODPUT_PASSWORD_HASH": "correct horse"})
	if err == nil || !strings.Contains(err.Error(), "GOODPUT_PASSWORD_HASH") {
		t.Errorf("got %v", err)
	} else if strings.Contains(err.Error(), "correct horse") {
		t.Errorf("the password is in the log: %v", err)
	}
}

func TestLoadRefusesAnEmptyPasswordFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hash")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := load(map[string]string{"GOODPUT_PASSWORD_HASH_FILE": file}); err == nil {
		t.Error("accepted")
	}
}

func TestLoadPublicResults(t *testing.T) {
	got, err := load(map[string]string{"GOODPUT_PUBLIC_RESULTS": "true"})
	if err != nil {
		t.Fatal(err)
	}
	if !got.PublicResults {
		t.Error("not public")
	}

	for name, value := range map[string]string{
		"GOODPUT_PASSWORD_HASH": hash, "GOODPUT_AUTH_HEADER": "Remote-User",
	} {
		_, err := load(map[string]string{
			"GOODPUT_PUBLIC_RESULTS": "true", "GOODPUT_TRUSTED_PROXIES": "10.0.0.0/8", name: value,
		})
		if err == nil {
			t.Errorf("accepted together with %s", name)
		}
	}
}

func TestLoadNamesEveryMistake(t *testing.T) {
	_, err := load(map[string]string{
		"GOODPUT_MAX_STREAMS":        "0",
		"GOODPUT_CHART_DAYS":         "-1",
		"GOODPUT_RESULT_DAYS":        "week",
		"GOODPUT_TRUSTED_PROXIES":    "traefik",
		"GOODPUT_PASSWORD_HASH":      "a",
		"GOODPUT_PASSWORD_HASH_FILE": "/run/secrets/b",
		"GOODPUT_PUBLIC_RESULTS":     "maybe",
		"GOODPUT_LOG_LEVEL":          "loud",
		"GOODPUT_TOKEN":              "short",
	})
	if err == nil {
		t.Fatal("accepted")
	}
	for _, name := range []string{
		"GOODPUT_MAX_STREAMS", "GOODPUT_CHART_DAYS", "GOODPUT_RESULT_DAYS", "GOODPUT_TRUSTED_PROXIES", "GOODPUT_PASSWORD_HASH_FILE",
		"GOODPUT_PUBLIC_RESULTS", "GOODPUT_LOG_LEVEL", "GOODPUT_TOKEN",
	} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%s is missing from %q", name, err)
		}
	}
}

func TestLoadRefusesAnAuthHeaderFromAnyone(t *testing.T) {
	for _, proxies := range []string{"", ","} {
		_, err := load(map[string]string{
			"GOODPUT_AUTH_HEADER": "Remote-User", "GOODPUT_TRUSTED_PROXIES": proxies,
		})
		if err == nil {
			t.Errorf("accepted with %q as trusted proxies", proxies)
		}
	}
}
