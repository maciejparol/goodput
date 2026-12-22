package main

import (
	"os"
	"strings"
	"testing"

	"github.com/maciejparol/goodput/internal/config"
)

func output(t *testing.T, args ...string) string {
	t.Helper()
	var out strings.Builder
	if err := run(args, &out); err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return out.String()
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"--help"}, {"-h"}, {"hash-password", "--help"}, {"healthcheck", "-h"}} {
		if output(t, args...) != help {
			t.Errorf("%v does not print the help", args)
		}
	}
	for _, args := range [][]string{{"test", "--help"}, {"test", "-h"}, {"test", "http://a", "--help"}} {
		if output(t, args...) != testHelp {
			t.Errorf("%v does not print the help of test", args)
		}
	}
}

func TestVersion(t *testing.T) {
	for _, arg := range []string{"version", "--version"} {
		if got := output(t, arg); got != version+"\n" {
			t.Errorf("%s prints %q", arg, got)
		}
	}
}

func TestEveryVariableIsDescribed(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = config.Load(func(name string) string {
		if !strings.Contains(help, "\n  "+name+" ") {
			t.Errorf("the help does not describe %s", name)
		}
		if !strings.Contains(string(readme), "\n| `"+name+"` |") {
			t.Errorf("the README does not describe %s", name)
		}
		return ""
	})
}

func TestHelpFitsATerminal(t *testing.T) {
	for line := range strings.Lines(help + testHelp) {
		if len(strings.TrimSpace(line)) > 0 && len(strings.TrimRight(line, "\n")) > 80 {
			t.Errorf("too long: %s", line)
		}
	}
}
