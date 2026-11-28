package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func splitCommandLine(line string) []string {
	var args []string
	var cur strings.Builder
	inQuote := rune(0)
	escaped := false

	for _, r := range line {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if inQuote != 0 {
			if r == inQuote {
				inQuote = 0
			} else {
				cur.WriteRune(r)
			}
			continue
		}
		if r == '"' || r == '\'' {
			inQuote = r
			continue
		}
		if r == ' ' || r == '\t' {
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}

// StartRepl runs the interactive command loop sharing the exact same Cobra
// command tree as one-shot invocations.
func StartRepl(version, buildTime string, in io.Reader, out io.Writer) error {
	_, _ = fmt.Fprintln(out, "MEDE-CLI — console interativo (digite 'help' ou 'exit')")
	scanner := bufio.NewScanner(in)
	for {
		_, _ = fmt.Fprint(out, "mede> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" || line == "quit" {
			break
		}

		args := splitCommandLine(line)
		if len(args) == 0 {
			continue
		}
		root := BuildRootCommand(version, buildTime)
		root.SetOut(out)
		root.SetErr(out)
		root.SetArgs(args)
		if err := root.Execute(); err != nil {
			_, _ = fmt.Fprintf(out, "Erro: %v\n", err)
		}
	}
	return scanner.Err()
}
