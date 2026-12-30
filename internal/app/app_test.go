package app

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type traceEntry struct {
	Args   []string `json:"args,omitempty"`
	Rows   []string `json:"rows,omitempty"`
	Editor []string `json:"editor,omitempty"`
}

type planAction struct {
	Key  string `json:"key,omitempty"`
	Exit *int   `json:"exit,omitempty"`
}

type testHarness struct {
	t         *testing.T
	base      string
	project   string
	subdir    string
	configDir string
	binDir    string
	traceFile string
	planFile  string
	env       map[string]string
}

func newTestHarness(t *testing.T) *testHarness {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required")
	}
	pythonPath, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is required for mock fzf/editor")
	}

	base := t.TempDir()
	// Resolve symlinks (e.g. /var -> /private/var on macOS) so git rev-parse matches.
	if resolved, err := filepath.EvalSymlinks(base); err == nil {
		base = resolved
	}

	project := filepath.Join(base, "project with spaces")
	subdir := filepath.Join(project, "nested")
	configDir := filepath.Join(base, "config with spaces")
	binDir := filepath.Join(base, "bin")
	for _, dir := range []string{subdir, binDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	gitInit := exec.Command("git", "init", "-q", project)
	if out, err := gitInit.CombinedOutput(); err != nil {
		t.Fatalf("git init failed: %v (%s)", err, string(out))
	}

	traceFile := filepath.Join(base, "trace.jsonl")
	planFile := filepath.Join(base, "plan.json")
	if err := os.WriteFile(planFile, []byte("[]"), 0o600); err != nil {
		t.Fatal(err)
	}

	h := &testHarness{
		t:         t,
		base:      base,
		project:   project,
		subdir:    subdir,
		configDir: configDir,
		binDir:    binDir,
		traceFile: traceFile,
		planFile:  planFile,
		env: map[string]string{
			"XDG_CONFIG_HOME": configDir,
			"HOME":            base,
			"EDITOR":          "pc-test-editor --wait",
			"PC_TRACE":        traceFile,
			"PC_PLAN":         planFile,
		},
	}

	h.writeExec(pythonPath, "fzf", `
import json, os, sys
from pathlib import Path
plan_file = Path(os.environ["PC_PLAN"])
plan = json.loads(plan_file.read_text())
action = plan.pop(0) if plan else {}
plan_file.write_text(json.dumps(plan))
rows = [row for row in sys.stdin.read().splitlines() if row]
with open(os.environ["PC_TRACE"], "a") as trace:
    trace.write(json.dumps({"args": sys.argv[1:], "rows": rows}) + "\n")
if "exit" in action and action["exit"] is not None:
    sys.exit(action["exit"])
if "--expect=ctrl-g" in sys.argv:
    print(action.get("key", ""))
if rows:
    print(rows[0])
else:
    sys.exit(1)
`)
	h.writeExec(pythonPath, "pc-test-editor", `
import json, os, sys
with open(os.environ["PC_TRACE"], "a") as trace:
    trace.write(json.dumps({"editor": sys.argv[1:]}) + "\n")
sys.exit(int(os.environ.get("PC_EDITOR_STATUS", "0")))
`)

	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("PC_TRACE", traceFile)
	t.Setenv("PC_PLAN", planFile)
	return h
}

func (h *testHarness) writeExec(pythonPath, name, body string) {
	h.t.Helper()
	script := filepath.Join(h.binDir, name)
	content := "#!" + pythonPath + "\n" + body
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		h.t.Fatalf("write mock %s: %v", name, err)
	}
}

func (h *testHarness) writeLibrary(scope Scope, contents string) string {
	h.t.Helper()
	var path string
	if scope == ScopeGlobal {
		path = LibraryPath(h.configDir, ScopeGlobal, "")
	} else {
		path = LibraryPath(h.configDir, ScopeProject, h.project)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		h.t.Fatal(err)
	}
	return path
}

func (h *testHarness) run(args []string, cwd string, plan []planAction) (int, string, string) {
	h.t.Helper()
	if cwd == "" {
		cwd = h.base
	}
	if plan == nil {
		plan = []planAction{}
	}
	planBytes, err := json.Marshal(plan)
	if err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(h.planFile, planBytes, 0o600); err != nil {
		h.t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Run(args, IO{
		Stdin:  strings.NewReader(""),
		Stdout: &stdout,
		Stderr: &stderr,
		Getenv: func(k string) string {
			if v, ok := h.env[k]; ok {
				return v
			}
			return os.Getenv(k)
		},
		UserHomeDir: func() (string, error) {
			return h.env["HOME"], nil
		},
		Getwd: func() (string, error) {
			return cwd, nil
		},
		Version: "0.1.0-test",
	})
	return code, stdout.String(), stderr.String()
}

func (h *testHarness) traces() []traceEntry {
	h.t.Helper()
	data, err := os.ReadFile(h.traceFile)
	if err != nil {
		h.t.Fatalf("read trace: %v", err)
	}
	var entries []traceEntry
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var entry traceEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			h.t.Fatalf("unmarshal trace %q: %v", line, err)
		}
		entries = append(entries, entry)
	}
	return entries
}

func intPtr(v int) *int { return &v }

func TestOutsideProjectDefaultsToGlobal(t *testing.T) {
	h := newTestHarness(t)
	h.writeLibrary(ScopeGlobal, "磁盘\tdf -h\n")

	code, stdout, stderr := h.run(nil, "", nil)
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	if stdout != "df -h\n" {
		t.Fatalf("stdout=%q, want %q", stdout, "df -h\n")
	}
	for _, arg := range h.traces()[0].Args {
		if arg == "--expect=ctrl-g" {
			t.Fatalf("unexpected --expect=ctrl-g outside git repo")
		}
	}
}

func TestNestedProjectDefaultsToProjectLibrary(t *testing.T) {
	h := newTestHarness(t)
	h.writeLibrary(ScopeGlobal, "全局\techo global\n")
	h.writeLibrary(ScopeProject, "项目\techo project\n")

	code, stdout, stderr := h.run(nil, h.subdir, nil)
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	if stdout != "echo project\n" {
		t.Fatalf("stdout=%q, want %q", stdout, "echo project\n")
	}
}

func TestSwitchBetweenProjectAndGlobalAndReset(t *testing.T) {
	h := newTestHarness(t)
	h.writeLibrary(ScopeGlobal, "全局\techo global\n")
	h.writeLibrary(ScopeProject, "项目\techo project\n")

	// Project -> Global
	code, stdout, stderr := h.run(nil, h.project, []planAction{{Key: "ctrl-g"}, {}})
	if code != 0 || stdout != "echo global\n" {
		t.Fatalf("switch to global: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// Explicit -g -> switch to Project
	code, stdout, stderr = h.run([]string{"-g"}, h.project, []planAction{{Key: "ctrl-g"}, {}})
	if code != 0 || stdout != "echo project\n" {
		t.Fatalf("switch to project: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// Reopening resets default back to Project
	code, stdout, stderr = h.run(nil, h.project, nil)
	if code != 0 || stdout != "echo project\n" {
		t.Fatalf("reopen default: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestEmptyProjectCanSwitchToGlobal(t *testing.T) {
	h := newTestHarness(t)
	h.writeLibrary(ScopeGlobal, "全局\techo global\n")

	code, stdout, stderr := h.run(nil, h.project, []planAction{{Key: "ctrl-g"}, {}})
	if code != 0 || stdout != "echo global\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	traces := h.traces()
	if len(traces) != 2 || len(traces[0].Rows) != 0 {
		t.Fatalf("unexpected traces: %#v", traces)
	}
}

func TestInvalidRowsFilteredAndCommandPreserved(t *testing.T) {
	h := newTestHarness(t)
	h.writeLibrary(ScopeGlobal, "missing separator\n\tno name\nblank\t  \n有效\techo 'a b'; printf '\\t'\tend\n")

	code, stdout, stderr := h.run(nil, "", nil)
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	want := "echo 'a b'; printf '\\t'\tend\n"
	if stdout != want {
		t.Fatalf("stdout=%q, want %q", stdout, want)
	}
	if len(h.traces()[0].Rows) != 1 {
		t.Fatalf("expected 1 filtered row, got %d", len(h.traces()[0].Rows))
	}
	headerArg := ""
	for _, arg := range h.traces()[0].Args {
		if strings.HasPrefix(arg, "--header=") {
			headerArg = arg
			break
		}
	}
	if !strings.Contains(headerArg, "Skipped 3 invalid lines") || !strings.Contains(headerArg, "lines 1, 2, 3") {
		t.Fatalf("expected invalid format warning in header, got %q", headerArg)
	}
}

func TestValidLibraryHasNoInvalidWarningInHeader(t *testing.T) {
	h := newTestHarness(t)
	h.writeLibrary(ScopeGlobal, "\n磁盘\tdf -h\n   \n")

	code, stdout, stderr := h.run(nil, "", nil)
	if code != 0 || stdout != "df -h\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	for _, arg := range h.traces()[0].Args {
		if strings.HasPrefix(arg, "--header=") && strings.Contains(arg, "Skipped") {
			t.Fatalf("unexpected invalid warning in header: %q", arg)
		}
	}
}

func TestMultiSpaceSeparatedRowWorksEndToEnd(t *testing.T) {
	h := newTestHarness(t)
	h.writeLibrary(ScopeGlobal, "Update rivet    cd ~/rivet-install && sudo python3 update.py\n")

	code, stdout, stderr := h.run(nil, "", nil)
	want := "cd ~/rivet-install && sudo python3 update.py\n"
	if code != 0 || stdout != want {
		t.Fatalf("code=%d stdout=%q stderr=%q, want %q", code, stdout, stderr, want)
	}
	for _, arg := range h.traces()[0].Args {
		if strings.HasPrefix(arg, "--header=") && strings.Contains(arg, "Skipped") {
			t.Fatalf("unexpected invalid warning in header: %q", arg)
		}
	}
}

func TestCancelDoesNotOutputOrCreateFiles(t *testing.T) {
	h := newTestHarness(t)
	code, stdout, _ := h.run(nil, "", []planAction{{Exit: intPtr(130)}})
	if code != 130 || stdout != "" {
		t.Fatalf("code=%d stdout=%q", code, stdout)
	}
	if _, err := os.Stat(filepath.Join(h.configDir, "project-commands")); !os.IsNotExist(err) {
		t.Fatalf("expected project-commands dir not to be created on cancel")
	}
}

func TestProjectOutsideGitFails(t *testing.T) {
	h := newTestHarness(t)
	code, _, stderr := h.run([]string{"--project"}, h.base, nil)
	if code != 1 || !strings.Contains(stderr, "Git") {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(h.traceFile); !os.IsNotExist(err) {
		t.Fatalf("fzf should not run when --project fails outside git")
	}
}

func TestEditGlobalAndProject(t *testing.T) {
	h := newTestHarness(t)

	// Combined short flag -ge inside project edits global
	code, _, stderr := h.run([]string{"-ge"}, h.project, nil)
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	globalPath := LibraryPath(h.configDir, ScopeGlobal, "")
	if _, err := os.Stat(filepath.Dir(globalPath)); err != nil {
		t.Fatalf("parent dir not created: %v", err)
	}
	traces := h.traces()
	if len(traces) != 1 || len(traces[0].Editor) != 2 || traces[0].Editor[0] != "--wait" || traces[0].Editor[1] != globalPath {
		t.Fatalf("unexpected editor trace: %#v", traces)
	}

	// Edit project preserves existing content
	projPath := h.writeLibrary(ScopeProject, "项目\techo project\n")
	code, _, stderr = h.run([]string{"--edit"}, h.subdir, nil)
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	content, err := os.ReadFile(projPath)
	if err != nil || string(content) != "项目\techo project\n" {
		t.Fatalf("library content changed: %q (%v)", string(content), err)
	}

	// Editor exit status propagates
	t.Setenv("PC_EDITOR_STATUS", "7")
	code, _, _ = h.run([]string{"-e"}, "", nil)
	if code != 7 {
		t.Fatalf("expected editor exit code 7, got %d", code)
	}
}

func TestUnreadableLibraryFails(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("chmod 000 permission test is Unix non-root only")
	}
	h := newTestHarness(t)
	path := h.writeLibrary(ScopeGlobal, "全局\techo hi\n")
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })

	code, _, stderr := h.run(nil, "", nil)
	if code != 1 || !strings.Contains(stderr, path) {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
}

func TestEmptyXDGUsesHomeConfig(t *testing.T) {
	h := newTestHarness(t)
	h.env["XDG_CONFIG_HOME"] = ""
	code, _, stderr := h.run([]string{"-e"}, "", nil)
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	want := filepath.Join(h.base, ".config", "project-commands", "global.tsv")
	got := h.traces()[0].Editor[1]
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestConflictingAndUnknownFlagsRejected(t *testing.T) {
	h := newTestHarness(t)
	cases := [][]string{
		{"--global", "--project"},
		{"-gp"},
		{"--unknown"},
		{"unexpected"},
		{"init"},
		{"init", "nushell"},
		{"init", "bash", "extra"},
	}
	for _, args := range cases {
		code, _, _ := h.run(args, "", nil)
		if code != 2 {
			t.Errorf("args=%v: got exit %d, want 2", args, code)
		}
	}
}

func TestHelpVersionAndInitHaveNoSideEffects(t *testing.T) {
	h := newTestHarness(t)

	code, stdout, _ := h.run([]string{"--help"}, "", nil)
	if code != 0 || !strings.Contains(stdout, "Ctrl-G") {
		t.Fatalf("help: code=%d stdout=%q", code, stdout)
	}

	code, stdout, _ = h.run([]string{"--version"}, "", nil)
	if code != 0 || strings.TrimSpace(stdout) != "pc 0.1.0-test" {
		t.Fatalf("version: code=%d stdout=%q", code, stdout)
	}

	for _, sh := range []string{"fish", "bash", "pwsh", "zsh"} {
		code, stdout, stderr := h.run([]string{"init", sh}, "", nil)
		if code != 0 || stdout == "" {
			t.Fatalf("init %s: code=%d stderr=%q", sh, code, stderr)
		}
	}

	if _, err := os.Stat(h.traceFile); !os.IsNotExist(err) {
		t.Fatalf("expected no fzf/editor trace")
	}
	if _, err := os.Stat(filepath.Join(h.configDir, "project-commands")); !os.IsNotExist(err) {
		t.Fatalf("expected no config dir created")
	}
}
