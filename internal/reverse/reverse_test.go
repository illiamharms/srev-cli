package reverse

import (
	"errors"
	"testing"
)

func TestRunes(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"ascii", "srev", "vers"},
		{"unicode", "héllo", "olléh"},
		{"empty", "", ""},
		{"single", "x", "x"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Runes(tc.input); got != tc.want {
				t.Fatalf("Runes(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestWords(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"basic", "alpha beta", "beta alpha"},
		{"spaces", "  alpha   beta  ", "beta alpha"},
		{"empty", "   ", ""},
		{"single", "alpha", "alpha"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Words(tc.input); got != tc.want {
				t.Fatalf("Words(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	got, err := String("alpha beta", ModeWords)
	if err != nil {
		t.Fatalf("String returned error: %v", err)
	}
	if got != "beta alpha" {
		t.Fatalf("String words = %q, want beta alpha", got)
	}

	got, err = String("abc", ModeRunes)
	if err != nil {
		t.Fatalf("String returned error: %v", err)
	}
	if got != "cba" {
		t.Fatalf("String runes = %q, want cba", got)
	}
}

func TestStringUnknownMode(t *testing.T) {
	_, err := String("x", "bytes")
	if !errors.Is(err, ErrUnknownMode) {
		t.Fatalf("String error = %v, want ErrUnknownMode", err)
	}
}
