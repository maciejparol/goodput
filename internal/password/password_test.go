package password

import (
	"errors"
	"strings"
	"testing"
)

func TestHash(t *testing.T) {
	made, err := New("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	text := made.String()
	if strings.Contains(text, "correct horse") || strings.Contains(text, "$") {
		t.Errorf("unsafe in a Compose file: %s", text)
	}

	read, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	for plain, want := range map[string]bool{
		"correct horse": true, "Correct horse": false, "correct horse ": false, "": false, text: false,
	} {
		if got := read.Matches(plain); got != want {
			t.Errorf("%q matches: %t", plain, got)
		}
	}
}

func TestKnownHash(t *testing.T) {
	hash, err := Parse("pbkdf2-sha256:1000:MDEyMzQ1Njc4OWFiY2RlZg:tiKWHy4FAGCWE8gn6GtKhaxD2OeeAUUWXFT_p1aaNl8")
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Matches("secret") {
		t.Error("does not match")
	}
}

func TestSamePasswordHashesDiffer(t *testing.T) {
	first, err := New("secret")
	if err != nil {
		t.Fatal(err)
	}
	second, err := New("secret")
	if err != nil {
		t.Fatal(err)
	}
	if first.String() == second.String() {
		t.Error("the salt is not random")
	}
}

func TestNoPassword(t *testing.T) {
	if _, err := New(""); !errors.Is(err, ErrEmpty) {
		t.Errorf("got %v", err)
	}
	var none Hash
	if !none.IsZero() || none.String() != "" || none.Matches("") {
		t.Error("no password lets someone in")
	}
}

func TestParseRefuses(t *testing.T) {
	const salt, key = "MDEyMzQ1Njc4OWFiY2RlZg", "tiKWHy4FAGCWE8gn6GtKhaxD2OeeAUUWXFT_p1aaNl8"
	for name, text := range map[string]string{
		"nothing":       "",
		"a password":    "correct horse",
		"bcrypt":        "$2y$10$abcdefghijklmnopqrstuv",
		"no iterations": "pbkdf2-sha256:0:" + salt + ":" + key,
		"a short salt":  "pbkdf2-sha256:1000:MDEy:" + key,
		"a cut key":     "pbkdf2-sha256:1000:" + salt + ":" + key[:20],
		"no key":        "pbkdf2-sha256:1000:" + salt + ":",
	} {
		_, err := Parse(text)
		if err == nil {
			t.Errorf("%s: accepted", name)
		} else if text != "" && strings.Contains(err.Error(), text) {
			t.Errorf("%s: the error repeats it: %v", name, err)
		}
	}
}
