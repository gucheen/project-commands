package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// ParseEditorCommand splits an EDITOR string into executable and arguments.
// It supports single and double quotes while preserving Windows backslashes.
func ParseEditorCommand(editor string, goos string) []string {
	trimmed := strings.TrimSpace(editor)
	if trimmed == "" {
		if goos == "windows" {
			return []string{"notepad"}
		}
		return []string{"vi"}
	}

	var args []string
	var current strings.Builder
	var quote byte
	hasToken := false

	for i := 0; i < len(trimmed); i++ {
		ch := trimmed[i]
		if quote != 0 {
			if ch == '\\' && quote == '"' && i+1 < len(trimmed) && trimmed[i+1] == '"' {
				current.WriteByte('"')
				i++
				continue
			}
			if ch == quote {
				quote = 0
				continue
			}
			current.WriteByte(ch)
			continue
		}

		switch ch {
		case '\'', '"':
			quote = ch
			hasToken = true
		case ' ', '\t':
			if hasToken {
				args = append(args, current.String())
				current.Reset()
				hasToken = false
			}
		default:
			current.WriteByte(ch)
			hasToken = true
		}
	}
	if hasToken {
		args = append(args, current.String())
	}

	if len(args) == 0 {
		if goos == "windows" {
			return []string{"notepad"}
		}
		return []string{"vi"}
	}
	return args
}

func runEditor(file string, editorEnv string, stdin io.Reader, stdout, stderr io.Writer) int {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		fmt.Fprintf(stderr, "pc: failed to create library directory: %v\n", err)
		return 1
	}

	parts := ParseEditorCommand(editorEnv, runtime.GOOS)
	cmd := exec.Command(parts[0], append(parts[1:], file)...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(stderr, "pc: failed to launch editor %q: %v\n", parts[0], err)
		return 1
	}
	return 0
}
