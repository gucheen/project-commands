package app

import (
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

func TestLibraryPath(t *testing.T) {
	configRoot := filepath.Join("/home/alice", ".config")

	global := LibraryPath(configRoot, ScopeGlobal, "")
	wantGlobal := filepath.Join(configRoot, "project-commands", "global.tsv")
	if global != wantGlobal {
		t.Fatalf("global = %q, want %q", global, wantGlobal)
	}

	posixProj := LibraryPath(configRoot, ScopeProject, "/work/my-app")
	wantPosix := filepath.Join(configRoot, "project-commands", "work", "my-app", "commands.tsv")
	if posixProj != wantPosix {
		t.Fatalf("posix project = %q, want %q", posixProj, wantPosix)
	}

	winProj := LibraryPath(configRoot, ScopeProject, "C:/Users/alice/my-app")
	wantWin := filepath.Join(configRoot, "project-commands", "C", "Users", "alice", "my-app", "commands.tsv")
	if winProj != wantWin {
		t.Fatalf("windows project = %q, want %q", winProj, wantWin)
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
	if got := formatInvalidWarning([]int{1}); !strings.Contains(got, "1 行") || !strings.Contains(got, "第 1 行") {
		t.Fatalf("single: got %q", got)
	}
	if got := formatInvalidWarning([]int{2, 5, 6}); !strings.Contains(got, "3 行") || !strings.Contains(got, "第 2, 5, 6 行") {
		t.Fatalf("three: got %q", got)
	}
	if got := formatInvalidWarning([]int{1, 2, 3, 4}); !strings.Contains(got, "4 行") || !strings.Contains(got, "第 1, 2, 3 等行") {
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
