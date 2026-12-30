package app

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Scope string

const (
	ScopeGlobal  Scope = "global"
	ScopeProject Scope = "project"
)

// ConfigRoot returns XDG_CONFIG_HOME when set and non-empty, otherwise ~/.config.
func ConfigRoot(getenv func(string) string, userHomeDir func() (string, error)) (string, error) {
	if xdg := getenv("XDG_CONFIG_HOME"); xdg != "" {
		return xdg, nil
	}
	home, err := userHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("failed to determine user home directory: %w", err)
	}
	return filepath.Join(home, ".config"), nil
}

// GitRoot detects the top-level directory of the current Git repository.
// Returns an empty string when dir is not inside a Git work tree.
func GitRoot(dir string) string {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(out), "\r\n")
}

// LibraryPath returns the TSV file path for the given scope.
// Project libraries are stored flat under <configRoot>/project-commands/projects/<name>-<hash>.tsv,
// where <hash> is the first 8 hex chars of SHA-256 over the normalized absolute repository root.
func LibraryPath(configRoot string, scope Scope, gitRoot string) string {
	base := filepath.Join(configRoot, "project-commands")
	if scope == ScopeGlobal {
		return filepath.Join(base, "global.tsv")
	}
	return filepath.Join(base, "projects", projectFileName(gitRoot))
}

func projectFileName(gitRoot string) string {
	norm := NormalizeProjectRoot(gitRoot)
	sum := sha256.Sum256([]byte(norm))
	shortHash := hex.EncodeToString(sum[:4])

	name := norm
	if idx := strings.LastIndexByte(norm, '/'); idx >= 0 {
		name = norm[idx+1:]
	}
	name = sanitizeProjectName(name)
	if name == "" {
		return shortHash + ".tsv"
	}
	return name + "-" + shortHash + ".tsv"
}

func sanitizeProjectName(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			b.WriteByte('_')
		} else {
			b.WriteRune(r)
		}
	}
	return strings.Trim(b.String(), " .")
}

// NormalizeProjectRoot turns an absolute POSIX or Windows repository root
// into a slash-separated relative path safe for nesting under the library root.
func NormalizeProjectRoot(root string) string {
	normalized := strings.ReplaceAll(root, "\\", "/")
	normalized = strings.TrimRight(normalized, "/")

	// Windows drive-letter path: C:/Users/alice/app -> C/Users/alice/app
	if len(normalized) >= 2 && isASCIIAlpha(normalized[0]) && normalized[1] == ':' {
		drive := strings.ToUpper(normalized[:1])
		rest := strings.TrimLeft(normalized[2:], "/")
		if rest == "" {
			return drive
		}
		return drive + "/" + rest
	}

	// POSIX absolute path (/work/app) or UNC path (//server/share/app)
	return strings.TrimLeft(normalized, "/")
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// ParseResult holds the valid TSV rows and 1-based line numbers of non-empty invalid lines.
type ParseResult struct {
	Rows         []string
	InvalidLines []int
}

// ReadLibrary reads a TSV library file and returns valid rows along with the 1-based
// line numbers of non-empty rows that could not be parsed.
// If the file does not exist, it returns an empty ParseResult and nil error.
func ReadLibrary(path string) (ParseResult, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ParseResult{}, nil
		}
		return ParseResult{}, err
	}
	defer f.Close()

	return ParseLibrary(f)
}

// ParseLibrary extracts valid TSV rows from r, tolerating CRLF line endings
// and arbitrarily long command lines, while recording 1-based line numbers
// of non-empty lines that do not match `<name>\t<command>`.
func ParseLibrary(r io.Reader) (ParseResult, error) {
	reader := bufio.NewReader(r)
	var result ParseResult
	lineNo := 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return ParseResult{}, err
		}
		if line == "" && errors.Is(err, io.EOF) {
			break
		}
		lineNo++
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) != "" {
			if isValidRow(line) {
				result.Rows = append(result.Rows, line)
			} else {
				result.InvalidLines = append(result.InvalidLines, lineNo)
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
	}
	return result, nil
}

// ReadValidRows reads a TSV library file and returns rows that contain a non-empty name,
// a literal tab separator, and a command with at least one non-whitespace character.
// If the file does not exist, it returns (nil, nil).
func ReadValidRows(path string) ([]string, error) {
	res, err := ReadLibrary(path)
	if err != nil {
		return nil, err
	}
	return res.Rows, nil
}

// ParseValidRows extracts valid TSV rows from r, tolerating CRLF line endings
// and arbitrarily long command lines.
func ParseValidRows(r io.Reader) ([]string, error) {
	res, err := ParseLibrary(r)
	if err != nil {
		return nil, err
	}
	return res.Rows, nil
}

func splitRow(line string) (string, string, bool) {
	line = strings.TrimRight(line, "\r\n")
	if tab := strings.IndexByte(line, '\t'); tab >= 0 {
		if tab == 0 {
			return "", "", false
		}
		cmd := line[tab+1:]
		if strings.TrimSpace(cmd) == "" {
			return "", "", false
		}
		return line[:tab], cmd, true
	}

	idx := strings.Index(line, "  ")
	if idx <= 0 || strings.TrimSpace(line[:idx]) == "" {
		return "", "", false
	}
	end := idx + 2
	for end < len(line) && line[end] == ' ' {
		end++
	}
	cmd := line[end:]
	if strings.TrimSpace(cmd) == "" {
		return "", "", false
	}
	return line[:idx], cmd, true
}

func isValidRow(line string) bool {
	_, _, ok := splitRow(line)
	return ok
}

// ExtractCommand splits a valid row on the first tab (or first run of 2+ spaces
// when no tab is present) and returns the command verbatim.
func ExtractCommand(row string) (string, bool) {
	_, cmd, ok := splitRow(row)
	return cmd, ok
}

// FormatRows joins valid rows for piping to fzf.
func FormatRows(rows []string) []byte {
	if len(rows) == 0 {
		return nil
	}
	var buf bytes.Buffer
	for _, row := range rows {
		buf.WriteString(row)
		buf.WriteByte('\n')
	}
	return buf.Bytes()
}
