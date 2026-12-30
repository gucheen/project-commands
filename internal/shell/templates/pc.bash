_pc_bash_is_passthrough() {
    local arg
    [[ ${1:-} == init ]] && return 0
    for arg in "$@"; do
        case ${arg} in
            -e|--edit|-h|--help|-V|--version)
                return 0
                ;;
            --*)
                ;;
            -*)
                [[ ${arg} == *[ehV]* ]] && return 0
                ;;
        esac
    done
    return 1
}

pc() {
    if _pc_bash_is_passthrough "$@" || [[ ! -t 1 ]]; then
        command pc "$@"
        return $?
    fi

    local selected status
    selected=$(command pc "$@")
    status=$?
    if [[ ${status} -ne 0 || -z ${selected} ]]; then
        return "${status}"
    fi

    history -s -- "${selected}"
    printf '%s\n' "${selected}"
    printf 'pc: appended to history; press ↑ to edit and run (Alt-Shift-P or Ctrl-X p inserts directly)\n' >&2
}

_pc_bash_widget() {
    local selected status
    selected=$(command pc)
    status=$?
    if [[ ${status} -eq 0 && -n ${selected} ]]; then
        READLINE_LINE=${selected}
        READLINE_POINT=${#selected}
    fi
}

_pc_bash_complete() {
    local cur=${COMP_WORDS[COMP_CWORD]:-}
    if ((COMP_CWORD == 1)); then
        COMPREPLY=($(compgen -W '-g --global -p --project -e --edit -V --version -h --help init' -- "${cur}"))
    elif [[ ${COMP_WORDS[1]:-} == init ]]; then
        COMPREPLY=($(compgen -W 'fish bash pwsh zsh --no-bind -h --help' -- "${cur}"))
    else
        COMPREPLY=($(compgen -W '-g --global -p --project -e --edit -V --version -h --help' -- "${cur}"))
    fi
}

complete -F _pc_bash_complete pc

# >>> pc-bind >>>
if [[ $- == *i* ]]; then
    for _pc_keymap in emacs-standard vi-insertion; do
        bind -m "${_pc_keymap}" -x '"\eP":_pc_bash_widget' 2>/dev/null || true
        bind -m "${_pc_keymap}" -x '"\C-xp":_pc_bash_widget' 2>/dev/null || true
    done
    unset _pc_keymap
fi
# <<< pc-bind <<<
