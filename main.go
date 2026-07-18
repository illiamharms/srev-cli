package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/illiamharms/srev-cli/internal/reverse"
)

const usageText = `Usage: srev [--mode runes|words] <text>...

Reverse the runes in text, or reverse the order of words.

Options:
  --mode runes   reverse characters (default)
  --mode words   reverse word order
  -h, --help     show this help
`

type options struct {
	mode string
	text string
	help bool
}

func parseArgs(args []string) (options, error) {
	opts := options{mode: reverse.ModeRunes}
	var parts []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			opts.help = true
		case arg == "--mode":
			if i+1 >= len(args) {
				return opts, errors.New("--mode needs a value")
			}
			i++
			opts.mode = args[i]
		case strings.HasPrefix(arg, "--mode="):
			opts.mode = strings.TrimPrefix(arg, "--mode=")
		case arg == "--":
			parts = append(parts, args[i+1:]...)
			i = len(args)
		case strings.HasPrefix(arg, "-") && arg != "-":
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			parts = append(parts, arg)
		}
	}
	if opts.help {
		return opts, nil
	}
	if opts.mode != reverse.ModeRunes && opts.mode != reverse.ModeWords {
		return opts, fmt.Errorf("unsupported mode %q", opts.mode)
	}
	if len(parts) == 0 {
		return opts, errors.New("missing text")
	}
	opts.text = strings.Join(parts, " ")
	return opts, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "srev:", err)
		fmt.Fprintln(stderr)
		fmt.Fprint(stderr, usageText)
		return 2
	}
	if opts.help {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	out, err := reverse.String(opts.text, opts.mode)
	if err != nil {
		fmt.Fprintln(stderr, "srev:", err)
		return 1
	}
	fmt.Fprintln(stdout, out)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
