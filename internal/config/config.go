package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/maciejparol/goodput/internal/password"
)

const minTokenLength = 20

type Config struct {
	Address        string
	Database       string
	MaxStreams     int
	ChartDays      int
	ResultDays     int
	TrustedProxies []netip.Prefix
	Username       string
	PasswordHash   password.Hash
	AuthHeader     string
	PublicResults  bool
	Token          string
	LogLevel       slog.Level
}

func Load(getenv func(string) string) (Config, error) {
	withDefault := func(name, fallback string) string {
		if value := getenv(name); value != "" {
			return value
		}
		return fallback
	}

	c := Config{
		Address:    withDefault("GOODPUT_ADDRESS", ":8080"),
		Database:   withDefault("GOODPUT_DATABASE", "/data/goodput.db"),
		Username:   withDefault("GOODPUT_USERNAME", "admin"),
		AuthHeader: getenv("GOODPUT_AUTH_HEADER"),
		Token:      getenv("GOODPUT_TOKEN"),
	}

	var errs []error
	var err error
	if c.MaxStreams, err = parseMaxStreams(withDefault("GOODPUT_MAX_STREAMS", "50")); err != nil {
		errs = append(errs, fmt.Errorf("GOODPUT_MAX_STREAMS: %w", err))
	}
	if c.ChartDays, err = parseDays(withDefault("GOODPUT_CHART_DAYS", "30")); err != nil {
		errs = append(errs, fmt.Errorf("GOODPUT_CHART_DAYS: %w", err))
	}
	if c.ResultDays, err = parseDays(withDefault("GOODPUT_RESULT_DAYS", "0")); err != nil {
		errs = append(errs, fmt.Errorf("GOODPUT_RESULT_DAYS: %w", err))
	}
	if c.TrustedProxies, err = parsePrefixes(getenv("GOODPUT_TRUSTED_PROXIES")); err != nil {
		errs = append(errs, fmt.Errorf("GOODPUT_TRUSTED_PROXIES: %w", err))
	}
	if c.PasswordHash, err = readPasswordHash(getenv); err != nil {
		errs = append(errs, err)
	}
	if c.PublicResults, err = parseSwitch(withDefault("GOODPUT_PUBLIC_RESULTS", "false")); err != nil {
		errs = append(errs, fmt.Errorf("GOODPUT_PUBLIC_RESULTS: %w", err))
	}
	if err := c.LogLevel.UnmarshalText([]byte(withDefault("GOODPUT_LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, fmt.Errorf("GOODPUT_LOG_LEVEL: %w", err))
	}
	if c.Token != "" && len(c.Token) < minTokenLength {
		errs = append(errs, fmt.Errorf("GOODPUT_TOKEN: shorter than %d characters, so it could be guessed", minTokenLength))
	}
	if c.AuthHeader != "" && len(c.TrustedProxies) == 0 {
		errs = append(errs, errors.New(
			"GOODPUT_AUTH_HEADER needs GOODPUT_TRUSTED_PROXIES, or anyone could send the header"))
	}
	if c.PublicResults && (!c.PasswordHash.IsZero() || c.AuthHeader != "") {
		errs = append(errs, errors.New(
			"GOODPUT_PUBLIC_RESULTS leaves nothing to sign in for: unset it, or the password and GOODPUT_AUTH_HEADER"))
	}
	return c, errors.Join(errs...)
}

func parseSwitch(value string) (bool, error) {
	on, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%q is neither true nor false", value)
	}
	return on, nil
}

func parseMaxStreams(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%q is not a positive number", value)
	}
	return n, nil
}

func parseDays(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%q is not a number of days", value)
	}
	return n, nil
}

func parsePrefixes(list string) ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for item := range strings.SplitSeq(list, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if address, err := netip.ParseAddr(item); err == nil {
			prefixes = append(prefixes, netip.PrefixFrom(address, address.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil {
			return nil, fmt.Errorf("%q is neither an address nor a network", item)
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes, nil
}

func readPasswordHash(getenv func(string) string) (password.Hash, error) {
	name, text := "GOODPUT_PASSWORD_HASH", getenv("GOODPUT_PASSWORD_HASH")
	if file := getenv("GOODPUT_PASSWORD_HASH_FILE"); file != "" {
		if text != "" {
			return password.Hash{}, errors.New("set GOODPUT_PASSWORD_HASH or GOODPUT_PASSWORD_HASH_FILE, not both")
		}
		content, err := os.ReadFile(file) //nolint:gosec // path from the settings
		if err != nil {
			return password.Hash{}, fmt.Errorf("GOODPUT_PASSWORD_HASH_FILE: %w", err)
		}
		name, text = "GOODPUT_PASSWORD_HASH_FILE", strings.TrimSpace(string(content))
	} else if text == "" {
		return password.Hash{}, nil
	}

	hash, err := password.Parse(text)
	if err != nil {
		return password.Hash{}, fmt.Errorf("%s: %w", name, err)
	}
	return hash, nil
}
