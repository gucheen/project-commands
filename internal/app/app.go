package app

import (
	"fmt"
	"io"
	"os"

	"github.com/gucheen/project-commands/internal/shell"
)

type Options struct {
	Global  bool
	Project bool
	Edit    bool
	Help    bool
	Version bool
}

type IO struct {
	Stdin       io.Reader
	Stdout      io.Writer
	Stderr      io.Writer
	Getenv      func(string) string
	UserHomeDir func() (string, error)
	Getwd       func() (string, error)
	Version     string
}

func DefaultIO(version string) IO {
	return IO{
		Stdin:       os.Stdin,
		Stdout:      os.Stdout,
		Stderr:      os.Stderr,
		Getenv:      os.Getenv,
		UserHomeDir: os.UserHomeDir,
		Getwd:       os.Getwd,
		Version:     version,
	}
}

func Run(args []string, streams IO) int {
	if len(args) > 0 && args[0] == "init" {
		return runInit(args[1:], streams)
	}

	opts, err := parseOptions(args)
	if err != nil {
		fmt.Fprintf(streams.Stderr, "pc: %v\n", err)
		return 2
	}

	if opts.Help {
		printHelp(streams.Stdout)
		return 0
	}
	if opts.Version {
		v := streams.Version
		if v == "" {
			v = "dev"
		}
		fmt.Fprintf(streams.Stdout, "pc %s\n", v)
		return 0
	}

	cwd := ""
	if streams.Getwd != nil {
		if d, err := streams.Getwd(); err == nil {
			cwd = d
		}
	}

	gitRoot := GitRoot(cwd)
	if opts.Project && gitRoot == "" {
		fmt.Fprintln(streams.Stderr, "pc: not inside a Git repository.")
		return 1
	}

	scope := ScopeGlobal
	if gitRoot != "" && !opts.Global {
		scope = ScopeProject
	}

	configRoot, err := ConfigRoot(streams.Getenv, streams.UserHomeDir)
	if err != nil {
		fmt.Fprintf(streams.Stderr, "pc: %v\n", err)
		return 1
	}

	if opts.Edit {
		file := LibraryPath(configRoot, scope, gitRoot)
		return runEditor(file, streams.Getenv("EDITOR"), streams.Stdin, streams.Stdout, streams.Stderr)
	}

	return runPicker(configRoot, scope, gitRoot, streams.Stdout, streams.Stderr)
}

func runInit(args []string, streams IO) int {
	noBind := false
	var target string

	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			printInitHelp(streams.Stdout)
			return 0
		case "--no-bind":
			noBind = true
		default:
			if len(arg) > 0 && arg[0] == '-' {
				fmt.Fprintf(streams.Stderr, "pc init: unsupported flag: %s\n", arg)
				return 2
			}
			if target != "" {
				fmt.Fprintf(streams.Stderr, "pc init: unexpected argument: %s\n", arg)
				return 2
			}
			target = arg
		}
	}

	if target == "" {
		fmt.Fprintln(streams.Stderr, "pc init: please specify a shell (fish, bash, pwsh, or zsh).")
		return 2
	}

	script, err := shell.InitScript(target, shell.InitOptions{NoBind: noBind})
	if err != nil {
		fmt.Fprintf(streams.Stderr, "pc init: %v\n", err)
		return 2
	}
	fmt.Fprint(streams.Stdout, script)
	return 0
}

func parseOptions(args []string) (Options, error) {
	var opts Options
	for _, arg := range args {
		switch arg {
		case "-g", "--global":
			opts.Global = true
		case "-p", "--project":
			opts.Project = true
		case "-e", "--edit":
			opts.Edit = true
		case "-h", "--help":
			opts.Help = true
		case "-V", "--version":
			opts.Version = true
		default:
			if len(arg) > 2 && arg[0] == '-' && arg[1] != '-' {
				for i := 1; i < len(arg); i++ {
					switch arg[i] {
					case 'g':
						opts.Global = true
					case 'p':
						opts.Project = true
					case 'e':
						opts.Edit = true
					case 'h':
						opts.Help = true
					case 'V':
						opts.Version = true
					default:
						return Options{}, fmt.Errorf("unsupported flag: -%c", arg[i])
					}
				}
				continue
			}
			return Options{}, fmt.Errorf("unsupported argument: %s", arg)
		}
	}

	if opts.Global && opts.Project {
		return Options{}, fmt.Errorf("--global and --project cannot be used together")
	}
	return opts, nil
}

func printHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: pc [--global | --project] [--edit]
       pc init <fish | bash | pwsh | zsh> [--no-bind]
Uses the project library inside a Git repository and the global library outside.
  -g, --global   Use the global command library
  -p, --project  Use the current Git project's command library
  -e, --edit     Edit the selected command library
  -V, --version  Show version
  -h, --help     Show help
Picker keys: Ctrl-G switch library, Enter insert into command line, Esc cancel.
`)
}

func printInitHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: pc init <fish | bash | pwsh | zsh> [--no-bind]
Output the integration script for the specified shell (wrapper, completions, and keybindings).
  --no-bind  Skip default keybindings; install wrapper and completions only
  -h, --help Show help
`)
}
