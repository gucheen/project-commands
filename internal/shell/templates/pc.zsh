_pc_zsh_is_passthrough() {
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
    if _pc_zsh_is_passthrough "$@" || [[ ! -t 1 ]]; then
        command pc "$@"
        return $?
    fi

    local selected rc
    selected=$(command pc "$@")
    rc=$?
    if [[ ${rc} -ne 0 || -z ${selected} ]]; then
        return "${rc}"
    fi
    print -z -- "${selected}"
}

_pc_zsh_widget() {
    local selected rc
    selected=$(command pc)
    rc=$?
    if [[ ${rc} -eq 0 && -n ${selected} ]]; then
        BUFFER=${selected}
        CURSOR=${#BUFFER}
    fi
    zle reset-prompt
}

if (( $+functions[compdef] )); then
    _pc_zsh_complete() {
        local -a opts
        if [[ ${words[2]:-} == init ]]; then
            opts=(
                'fish:Output Fish integration script'
                'bash:Output Bash integration script'
                'pwsh:Output PowerShell 7 integration script'
                'zsh:Output Zsh integration script'
                '--no-bind:Skip default keybindings'
                '-h:Show help'
                '--help:Show help'
            )
        else
            opts=(
                '-g:Use the global command library'
                '--global:Use the global command library'
                '-p:Use the current Git project command library'
                '--project:Use the current Git project command library'
                '-e:Edit the selected command library'
                '--edit:Edit the selected command library'
                '-V:Show version'
                '--version:Show version'
                '-h:Show help'
                '--help:Show help'
                'init:Output shell integration script'
            )
        fi
        _describe 'pc' opts
    }
    compdef _pc_zsh_complete pc
fi

# >>> pc-bind >>>
if [[ -o interactive ]]; then
    zle -N _pc_zsh_widget
    bindkey '\eP' _pc_zsh_widget
    bindkey '^Xp' _pc_zsh_widget
    bindkey -M viins '\eP' _pc_zsh_widget
    bindkey -M viins '^Xp' _pc_zsh_widget
fi
# <<< pc-bind <<<
