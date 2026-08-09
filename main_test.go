package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseArgsModeAfterText(t *testing.T) {
	opts, err := parseArgs([]string{"alpha-beta", "--mode", "words"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if opts.mode != "words" {
		t.Fatalf("mode = %q, want words", opts.mode)
	}
	if opts.text != "alpha-beta" {
		t.Fatalf("text = %q, want alpha-beta", opts.text)
	}
}

func TestParseArgsJoinsText(t *testing.T) {
	opts, err := parseArgs([]string{"alpha", "beta"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if opts.text != "alpha beta" {
		t.Fatalf("text = %q, want alpha beta", opts.text)
	}
}

func TestParseArgsRejectsUnknownFlag(t *testing.T) {
	if _, err := parseArgs([]string{"--bogus", "text"}); err == nil {
		t.Fatal("parseArgs accepted an unknown flag")
	}
}

func TestRunPrintsReversedText(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"abc", "--mode", "runes"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit code = %d, want 0", code)
	}
	if got := strings.TrimSpace(stdout.String()); got != "cba" {
		t.Fatalf("stdout = %q, want cba", got)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunUsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--mode", "nope", "x"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "unsupported mode") {
		t.Fatalf("stderr = %q, want unsupported mode", stderr.String())
	}
}
