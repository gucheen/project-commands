package shell

import (
	"os/exec"
	"strings"
	"testing"
)

func TestInitScriptsAndNoBind(t *testing.T) {
	cases := []struct {
		shell       string
		mustContain []string
		bindToken   string
	}{
		{"fish", []string{"function pc", "commandline -r", "complete -c pc"}, "bind alt-P pc"},
		{"bash", []string{"pc()", "_pc_bash_widget", "READLINE_LINE", "complete -F _pc_bash_complete pc"}, `bind -m "${_pc_keymap}" -x`},
		{"pwsh", []string{"__pc_capture", "UTF8Encoding", "Register-ArgumentCompleter -Native"}, "Set-PSReadLineKeyHandler -Chord 'Alt+P'"},
		{"powershell", []string{"__pc_capture"}, "Set-PSReadLineKeyHandler -Chord 'Enter'"},
		{"zsh", []string{"pc()", "print -z", "_pc_zsh_widget"}, `bindkey '\eP' _pc_zsh_widget`},
	}

	for _, tc := range cases {
		t.Run(tc.shell, func(t *testing.T) {
			withBind, err := InitScript(tc.shell, InitOptions{})
			if err != nil {
				t.Fatalf("InitScript(%q): %v", tc.shell, err)
			}
			for _, token := range tc.mustContain {
				if !strings.Contains(withBind, token) {
					t.Errorf("%s script missing %q", tc.shell, token)
				}
			}
			if !strings.Contains(withBind, tc.bindToken) {
				t.Errorf("%s script missing bind token %q", tc.shell, tc.bindToken)
			}
			if strings.Contains(withBind, bindBeginMarker) || strings.Contains(withBind, bindEndMarker) {
				t.Errorf("%s script leaked bind markers", tc.shell)
			}

			noBind, err := InitScript(tc.shell, InitOptions{NoBind: true})
			if err != nil {
				t.Fatalf("InitScript(%q, NoBind): %v", tc.shell, err)
			}
			if strings.Contains(noBind, tc.bindToken) {
				t.Errorf("%s --no-bind script still contains %q", tc.shell, tc.bindToken)
			}
		})
	}
}

func TestShellSyntaxCheckWhenAvailable(t *testing.T) {
	checks := []struct {
		shell string
		bin   string
		args  []string
	}{
		{"bash", "bash", []string{"-n"}},
		{"zsh", "zsh", []string{"-n"}},
		{"fish", "fish", []string{"--no-config", "-n"}},
	}

	for _, c := range checks {
		t.Run(c.shell, func(t *testing.T) {
			binPath, err := exec.LookPath(c.bin)
			if err != nil {
				t.Skipf("%s not installed", c.bin)
			}
			script, err := InitScript(c.shell, InitOptions{})
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binPath, c.args...)
			cmd.Stdin = strings.NewReader(script)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s syntax check failed: %v\n%s", c.shell, err, string(out))
			}
		})
	}
}

func TestPowerShellScriptIsPureASCII(t *testing.T) {
	script, err := InitScript("pwsh", InitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(script); i++ {
		if script[i] >= 0x80 {
			t.Fatalf("pwsh init script contains non-ASCII byte 0x%02x at offset %d", script[i], i)
		}
	}
}

func TestBashWidgetAndPassthroughBehavior(t *testing.T) {
	bashPath, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}
	script, err := InitScript("bash", InitOptions{NoBind: true})
	if err != nil {
		t.Fatal(err)
	}
	harness := script + `
command() {
    if [[ $1 == pc ]]; then
        shift
        if [[ ${1:-} == --edit ]]; then
            printf 'EDIT:%s\n' "$*"
            return 0
        fi
        printf "echo 'hi'\tthere\n"
        return 0
    fi
    builtin command "$@"
}
_pc_bash_is_passthrough --edit || exit 11
_pc_bash_is_passthrough -ge || exit 12
_pc_bash_is_passthrough init bash || exit 13
! _pc_bash_is_passthrough -g || exit 14
READLINE_LINE='old'
READLINE_POINT=3
_pc_bash_widget
[[ ${READLINE_LINE} == $'echo \'hi\'\tthere' ]] || exit 15
[[ ${READLINE_POINT} -eq ${#READLINE_LINE} ]] || exit 16
out=$(pc --edit)
[[ ${out} == 'EDIT:--edit' ]] || exit 17
`
	cmd := exec.Command(bashPath, "--noprofile", "--norc", "-c", harness)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("bash behavior check failed: %v\n%s", err, string(out))
	}
}

func TestFishWrapperBehavior(t *testing.T) {
	fishPath, err := exec.LookPath("fish")
	if err != nil {
		t.Skip("fish not installed")
	}
	script, err := InitScript("fish", InitOptions{NoBind: true})
	if err != nil {
		t.Fatal(err)
	}
	harness := script + `
__pc_is_passthrough -ge; or exit 21
__pc_is_passthrough init fish; or exit 22
not __pc_is_passthrough -g; or exit 23
`
	cmd := exec.Command(fishPath, "--no-config", "-c", harness)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fish behavior check failed: %v\n%s", err, string(out))
	}
}

func TestZshWidgetAndPassthroughBehavior(t *testing.T) {
	zshPath, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}
	script, err := InitScript("zsh", InitOptions{NoBind: true})
	if err != nil {
		t.Fatal(err)
	}
	harness := script + `
command() {
    if [[ $1 == pc ]]; then
        shift
        if [[ ${1:-} == --edit ]]; then
            printf 'EDIT:%s\n' "$*"
            return 0
        fi
        printf "echo 'hi'\tthere\n"
        return 0
    fi
    builtin command "$@"
}
zle() { :; }
_pc_zsh_is_passthrough --edit || exit 31
_pc_zsh_is_passthrough -ge || exit 32
_pc_zsh_is_passthrough init zsh || exit 33
! _pc_zsh_is_passthrough -g || exit 34
BUFFER='old'
CURSOR=3
_pc_zsh_widget
[[ ${BUFFER} == $'echo \'hi\'\tthere' ]] || exit 35
[[ ${CURSOR} -eq ${#BUFFER} ]] || exit 36
out=$(pc --edit)
[[ ${out} == 'EDIT:--edit' ]] || exit 37
`
	cmd := exec.Command(zshPath, "--no-rcs", "-c", harness)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("zsh behavior check failed: %v\n%s", err, string(out))
	}
}
