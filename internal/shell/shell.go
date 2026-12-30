package shell

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed templates/*
var templatesFS embed.FS

type InitOptions struct {
	NoBind bool
}

func InitScript(name string, opts InitOptions) (string, error) {
	var file string
	switch strings.ToLower(name) {
	case "fish":
		file = "templates/pc.fish"
	case "bash":
		file = "templates/pc.bash"
	case "pwsh", "powershell":
		file = "templates/pc.ps1"
	case "zsh":
		file = "templates/pc.zsh"
	default:
		return "", fmt.Errorf("unsupported shell: %s (expected: fish, bash, pwsh, zsh)", name)
	}

	raw, err := templatesFS.ReadFile(file)
	if err != nil {
		return "", err
	}
	script := strings.TrimPrefix(string(raw), "\uFEFF")
	if opts.NoBind {
		script = stripBindBlock(script)
	} else {
		script = removeBindMarkers(script)
	}
	return script, nil
}

const (
	bindBeginMarker = "# >>> pc-bind >>>"
	bindEndMarker   = "# <<< pc-bind <<<"
)

func stripBindBlock(script string) string {
	var out strings.Builder
	skipping := false
	for _, line := range strings.SplitAfter(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == bindBeginMarker {
			skipping = true
			continue
		}
		if trimmed == bindEndMarker {
			skipping = false
			continue
		}
		if !skipping {
			out.WriteString(line)
		}
	}
	return out.String()
}

func removeBindMarkers(script string) string {
	var out strings.Builder
	for _, line := range strings.SplitAfter(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == bindBeginMarker || trimmed == bindEndMarker {
			continue
		}
		out.WriteString(line)
	}
	return out.String()
}
