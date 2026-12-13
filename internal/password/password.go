package password

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	algorithm  = "pbkdf2-sha256"
	iterations = 600_000
	saltSize   = 16
)

var (
	ErrEmpty  = errors.New("the password is empty")
	errFormat = errors.New(`not a hash made by "goodput hash-password"`)

	encoding = base64.RawURLEncoding.Strict()
)

type Hash struct {
	iterations int
	salt       []byte
	key        []byte
}

func New(plain string) (Hash, error) {
	if plain == "" {
		return Hash{}, ErrEmpty
	}
	salt := make([]byte, saltSize)
	_, _ = rand.Read(salt)
	key, err := derive(plain, salt, iterations)
	if err != nil {
		return Hash{}, err
	}
	return Hash{iterations: iterations, salt: salt, key: key}, nil
}

func Parse(text string) (Hash, error) {
	parts := strings.Split(text, ":")
	if len(parts) != 4 || parts[0] != algorithm {
		return Hash{}, errFormat
	}
	count, err := strconv.Atoi(parts[1])
	if err != nil || count < 1 {
		return Hash{}, errFormat
	}
	salt, err := encoding.DecodeString(parts[2])
	if err != nil || len(salt) != saltSize {
		return Hash{}, errFormat
	}
	key, err := encoding.DecodeString(parts[3])
	if err != nil || len(key) != sha256.Size {
		return Hash{}, errFormat
	}
	return Hash{iterations: count, salt: salt, key: key}, nil
}

func (h Hash) String() string {
	if h.IsZero() {
		return ""
	}
	return strings.Join([]string{
		algorithm,
		strconv.Itoa(h.iterations),
		encoding.EncodeToString(h.salt),
		encoding.EncodeToString(h.key),
	}, ":")
}

func (h Hash) IsZero() bool {
	return len(h.key) == 0
}

func (h Hash) Matches(plain string) bool {
	if h.IsZero() {
		return false
	}
	key, err := derive(plain, h.salt, h.iterations)
	return err == nil && subtle.ConstantTimeCompare(key, h.key) == 1
}

func derive(plain string, salt []byte, count int) ([]byte, error) {
	key, err := pbkdf2.Key(sha256.New, plain, salt, count, sha256.Size)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	return key, nil
}
