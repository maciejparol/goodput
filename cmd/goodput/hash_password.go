package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/maciejparol/goodput/internal/password"
)

func hashPassword(in *os.File, out, prompts io.Writer) error {
	read := readLine
	if term.IsTerminal(int(in.Fd())) {
		read = func(in *os.File) (string, error) { return askTwice(in, prompts) }
	}
	plain, err := read(in)
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	hash, err := password.New(plain)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, hash)
	return err
}

func readLine(in *os.File) (string, error) {
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func askTwice(in *os.File, prompts io.Writer) (string, error) {
	ask := func(prompt string) (string, error) {
		_, _ = fmt.Fprint(prompts, prompt)
		typed, err := term.ReadPassword(int(in.Fd()))
		_, _ = fmt.Fprintln(prompts)
		return string(typed), err
	}
	first, err := ask("Password: ")
	if err != nil {
		return "", err
	}
	second, err := ask("Again: ")
	if err != nil {
		return "", err
	}
	if first != second {
		return "", errors.New("the passwords differ")
	}
	return first, nil
}
