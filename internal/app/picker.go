package app

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
)

func runPicker(configRoot string, initialScope Scope, gitRoot string, stdout, stderr io.Writer) int {
	fzfPath, err := exec.LookPath("fzf")
	if err != nil {
		fmt.Fprintln(stderr, "pc: fzf is required to pick commands.")
		return 1
	}

	scope := initialScope
	inProject := gitRoot != ""

	for {
		file := LibraryPath(configRoot, scope, gitRoot)
		label := "Global"
		editHint := "pc --global --edit"
		if scope == ScopeProject {
			label = "Project"
			editHint = "pc --project --edit"
		}

		lib, err := ReadLibrary(file)
		if err != nil {
			fmt.Fprintf(stderr, "pc: failed to read library: %s\n", file)
			return 1
		}

		header := "Enter: insert · Esc: cancel · " + editHint
		if inProject {
			header = "Ctrl-G: switch · " + header
		}
		if warn := formatInvalidWarning(lib.InvalidLines); warn != "" {
			header += "\n" + warn
		}

		args := []string{
			"--no-multi",
			"--height=~40%",
			"--min-height=5",
			"--layout=reverse",
			"--info=inline",
			"--prompt=" + label + " > ",
			"--header=" + header,
		}
		if inProject {
			args = append(args, "--expect=ctrl-g")
		}

		var out bytes.Buffer
		cmd := exec.Command(fzfPath, args...)
		cmd.Stdin = bytes.NewReader(FormatRows(lib.Rows))
		cmd.Stdout = &out
		cmd.Stderr = stderr

		runErr := cmd.Run()
		pickerStatus := 0
		if runErr != nil {
			var exitErr *exec.ExitError
			if errors.As(runErr, &exitErr) {
				pickerStatus = exitErr.ExitCode()
			} else {
				fmt.Fprintf(stderr, "pc: failed to run fzf: %v\n", runErr)
				return 1
			}
		}

		lines := splitOutputLines(out.String())

		if inProject {
			// fzf exits with 1 on an empty library even when an expected key was pressed.
			if pickerStatus <= 1 && len(lines) >= 1 && lines[0] == "ctrl-g" {
				if scope == ScopeProject {
					scope = ScopeGlobal
				} else {
					scope = ScopeProject
				}
				continue
			}
		}

		if pickerStatus != 0 {
			return pickerStatus
		}

		var selectedRow string
		if inProject {
			if len(lines) < 2 {
				return 1
			}
			selectedRow = lines[1]
		} else {
			if len(lines) < 1 {
				return 1
			}
			selectedRow = lines[0]
		}

		command, ok := ExtractCommand(selectedRow)
		if !ok {
			return 1
		}
		fmt.Fprintln(stdout, command)
		return 0
	}
}

func formatInvalidWarning(invalidLines []int) string {
	if len(invalidLines) == 0 {
		return ""
	}
	const maxShown = 3
	shown := invalidLines
	more := false
	if len(shown) > maxShown {
		shown = shown[:maxShown]
		more = true
	}
	nums := make([]string, len(shown))
	for i, n := range shown {
		nums[i] = strconv.Itoa(n)
	}
	lineWord := "lines"
	if len(invalidLines) == 1 {
		lineWord = "line"
	}
	lineDesc := lineWord + " " + strings.Join(nums, ", ")
	if more {
		lineDesc += ", ..."
	}
	return fmt.Sprintf("⚠ Skipped %d invalid %s (%s; separate name and command with a Tab or 2+ spaces)", len(invalidLines), lineWord, lineDesc)
}

func splitOutputLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}
