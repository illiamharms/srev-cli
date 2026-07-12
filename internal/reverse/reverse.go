package reverse

import (
	"errors"
	"fmt"
	"strings"
)

const (
	ModeRunes = "runes"
	ModeWords = "words"
)

var ErrUnknownMode = errors.New("unknown reverse mode")

func String(input, mode string) (string, error) {
	switch mode {
	case ModeRunes:
		return Runes(input), nil
	case ModeWords:
		return Words(input), nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnknownMode, mode)
	}
}

func Runes(input string) string {
	runes := []rune(input)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		runes[left], runes[right] = runes[right], runes[left]
	}
	return string(runes)
}

func Words(input string) string {
	fields := strings.Fields(input)
	for left, right := 0, len(fields)-1; left < right; left, right = left+1, right-1 {
		fields[left], fields[right] = fields[right], fields[left]
	}
	return strings.Join(fields, " ")
}
