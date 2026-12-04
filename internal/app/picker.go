package app

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

func runPicker(configRoot string, initialScope Scope, gitRoot string, stdout, stderr io.Writer) int {
	fzfPath, err := exec.LookPath("fzf")
	if err != nil {
		fmt.Fprintln(stderr, "pc: 需要安装 fzf 才能选择命令。")
		return 1
	}

	scope := initialScope
	inProject := gitRoot != ""

	for {
		file := LibraryPath(configRoot, scope, gitRoot)
		label := "全局命令"
		editHint := "pc --global --edit"
		if scope == ScopeProject {
			label = "项目命令"
			editHint = "pc --project --edit"
		}

		rows, err := ReadValidRows(file)
		if err != nil {
			fmt.Fprintf(stderr, "pc: 无法读取命令库：%s\n", file)
			return 1
		}

		header := "Enter 填入命令行 · Esc 取消 · " + editHint + " 编辑"
		args := []string{
			"--no-multi",
			"--height=~40%",
			"--min-height=5",
			"--layout=reverse",
			"--info=inline",
			"--prompt=" + label + " > ",
		}
		if inProject {
			header = "Ctrl-G 切换项目/全局 · " + header
			args = append(args, "--header="+header, "--expect=ctrl-g")
		} else {
			args = append(args, "--header="+header)
		}

		var out bytes.Buffer
		cmd := exec.Command(fzfPath, args...)
		cmd.Stdin = bytes.NewReader(FormatRows(rows))
		cmd.Stdout = &out
		cmd.Stderr = stderr

		runErr := cmd.Run()
		pickerStatus := 0
		if runErr != nil {
			var exitErr *exec.ExitError
			if errors.As(runErr, &exitErr) {
				pickerStatus = exitErr.ExitCode()
			} else {
				fmt.Fprintf(stderr, "pc: 运行 fzf 失败：%v\n", runErr)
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

func splitOutputLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}
