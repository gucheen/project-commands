package app

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestConfigRoot(t *testing.T) {
	home := func() (string, error) { return "/home/alice", nil }

	got, err := ConfigRoot(func(k string) string {
		if k == "XDG_CONFIG_HOME" {
			return "/custom/config"
		}
		return ""
	}, home)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/custom/config" {
		t.Fatalf("got %q, want %q", got, "/custom/config")
	}

	got, err = ConfigRoot(func(string) string { return "" }, home)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("/home/alice", ".config")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNormalizeProjectRoot(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"/work/my-app", "work/my-app"},
		{"/work/project with spaces/", "work/project with spaces"},
		{"C:/Users/alice/my-app", "C/Users/alice/my-app"},
		{`c:\Users\alice\my-app\`, "C/Users/alice/my-app"},
		{"D:/", "D"},
		{"//server/share/repo", "server/share/repo"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := NormalizeProjectRoot(tc.in); got != tc.want {
			t.Errorf("NormalizeProjectRoot(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func shortHash(norm string) string {
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:4])
}

func TestLibraryPath(t *testing.T) {
	configRoot := filepath.Join("/home/alice", ".config")
	projectsDir := filepath.Join(configRoot, "project-commands", "projects")

	global := LibraryPath(configRoot, ScopeGlobal, "")
	wantGlobal := filepath.Join(configRoot, "project-commands", "global.tsv")
	if global != wantGlobal {
		t.Fatalf("global = %q, want %q", global, wantGlobal)
	}

	posixProj := LibraryPath(configRoot, ScopeProject, "/work/my-app")
	wantPosix := filepath.Join(projectsDir, "my-app-"+shortHash("work/my-app")+".tsv")
	if posixProj != wantPosix {
		t.Fatalf("posix project = %q, want %q", posixProj, wantPosix)
	}

	// Same repo name in different directories must produce different files.
	otherProj := LibraryPath(configRoot, ScopeProject, "/other/my-app")
	if otherProj == posixProj {
		t.Fatalf("expected different paths for same-named repos, both got %q", posixProj)
	}
	if filepath.Dir(otherProj) != projectsDir {
		t.Fatalf("expected flat dir %q, got %q", projectsDir, filepath.Dir(otherProj))
	}

	// Windows path variants with different slashes / drive letter case produce the same path.
	winProj1 := LibraryPath(configRoot, ScopeProject, "C:/Users/alice/my-app")
	winProj2 := LibraryPath(configRoot, ScopeProject, `c:\Users\alice\my-app\`)
	wantWin := filepath.Join(projectsDir, "my-app-"+shortHash("C/Users/alice/my-app")+".tsv")
	if winProj1 != wantWin || winProj2 != wantWin {
		t.Fatalf("windows projects = (%q, %q), want %q", winProj1, winProj2, wantWin)
	}

	// Trailing dots / special characters are sanitized.
	weirdProj := LibraryPath(configRoot, ScopeProject, "/work/foo:bar.")
	wantWeird := filepath.Join(projectsDir, "foo_bar-"+shortHash("work/foo:bar.")+".tsv")
	if weirdProj != wantWeird {
		t.Fatalf("weird project = %q, want %q", weirdProj, wantWeird)
	}

	// Empty gitRoot falls back to <hash>.tsv.
	emptyProj := LibraryPath(configRoot, ScopeProject, "")
	wantEmpty := filepath.Join(projectsDir, shortHash("")+".tsv")
	if emptyProj != wantEmpty {
		t.Fatalf("empty project = %q, want %q", emptyProj, wantEmpty)
	}
}

func TestParseValidRowsAndExtractCommand(t *testing.T) {
	longCmd := "echo " + strings.Repeat("x", 80000)
	input := strings.Join([]string{
		"missing separator",
		"\tno name",
		"blank\t   \t ",
		"有效\techo 'a b'; printf '\\t'\tend",
		"Windows行\tdir /b\r",
		"超长\t" + longCmd,
	}, "\n")

	rows, err := ParseValidRows(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseValidRows error: %v", err)
	}
	wantRows := []string{
		"有效\techo 'a b'; printf '\\t'\tend",
		"Windows行\tdir /b",
		"超长\t" + longCmd,
	}
	if !reflect.DeepEqual(rows, wantRows) {
		t.Fatalf("rows mismatch:\ngot:  %#v\nwant: %#v", rows, wantRows)
	}

	cmd, ok := ExtractCommand(rows[0])
	if !ok || cmd != "echo 'a b'; printf '\\t'\tend" {
		t.Fatalf("ExtractCommand(rows[0]) = (%q, %v)", cmd, ok)
	}
	cmd, ok = ExtractCommand("Windows行\tdir /b\r\n")
	if !ok || cmd != "dir /b" {
		t.Fatalf("ExtractCommand(CRLF) = (%q, %v)", cmd, ok)
	}
}

func TestParseLibraryTracksInvalidLinesAndIgnoresBlankLines(t *testing.T) {
	input := strings.Join([]string{
		"",
		"missing separator",
		"   \t  ",
		"有效\techo ok",
		"Update rivet    cd ~/rivet-install && sudo python3 update.py",
		"\tno name",
		"  leading spaces only",
		"blank\t   ",
		"trailing spaces only    ",
		"",
	}, "\n")

	res, err := ParseLibrary(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseLibrary error: %v", err)
	}
	wantRows := []string{
		"有效\techo ok",
		"Update rivet    cd ~/rivet-install && sudo python3 update.py",
	}
	if !reflect.DeepEqual(res.Rows, wantRows) {
		t.Fatalf("rows = %#v, want %#v", res.Rows, wantRows)
	}
	wantInvalid := []int{2, 6, 7, 8, 9}
	if !reflect.DeepEqual(res.InvalidLines, wantInvalid) {
		t.Fatalf("invalidLines = %#v, want %#v", res.InvalidLines, wantInvalid)
	}

	cmd, ok := ExtractCommand(res.Rows[1])
	wantCmd := "cd ~/rivet-install && sudo python3 update.py"
	if !ok || cmd != wantCmd {
		t.Fatalf("ExtractCommand(multi-space) = (%q, %v), want (%q, true)", cmd, ok, wantCmd)
	}

	// Tab takes priority over multiple spaces in name or command.
	cmd, ok = ExtractCommand("name  with  spaces\techo  a  b")
	if !ok || cmd != "echo  a  b" {
		t.Fatalf("ExtractCommand(tab priority) = (%q, %v)", cmd, ok)
	}

	// Multiple spaces inside command are preserved after the first 2+ space run.
	cmd, ok = ExtractCommand("spaced  echo  a   b")
	if !ok || cmd != "echo  a   b" {
		t.Fatalf("ExtractCommand(internal spaces) = (%q, %v)", cmd, ok)
	}
}

func TestFormatInvalidWarning(t *testing.T) {
	if got := formatInvalidWarning(nil); got != "" {
		t.Fatalf("nil: got %q, want empty", got)
	}
	if got := formatInvalidWarning([]int{1}); !strings.Contains(got, "1 invalid line") || !strings.Contains(got, "line 1") {
		t.Fatalf("single: got %q", got)
	}
	if got := formatInvalidWarning([]int{2, 5, 6}); !strings.Contains(got, "3 invalid lines") || !strings.Contains(got, "lines 2, 5, 6") {
		t.Fatalf("three: got %q", got)
	}
	if got := formatInvalidWarning([]int{1, 2, 3, 4}); !strings.Contains(got, "4 invalid lines") || !strings.Contains(got, "lines 1, 2, 3, ...") {
		t.Fatalf("more than three: got %q", got)
	}
}

func TestParseEditorCommand(t *testing.T) {
	cases := []struct {
		editor string
		goos   string
		want   []string
	}{
		{"", "darwin", []string{"vi"}},
		{"", "linux", []string{"vi"}},
		{"", "windows", []string{"notepad"}},
		{"code --wait", "darwin", []string{"code", "--wait"}},
		{`"C:\Program Files\VS Code\bin\code.cmd" --wait`, "windows", []string{`C:\Program Files\VS Code\bin\code.cmd`, "--wait"}},
		{`'my editor' -w --reuse-window`, "linux", []string{"my editor", "-w", "--reuse-window"}},
	}
	for _, tc := range cases {
		got := ParseEditorCommand(tc.editor, tc.goos)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("ParseEditorCommand(%q, %q) = %#v, want %#v", tc.editor, tc.goos, got, tc.want)
		}
	}
}
