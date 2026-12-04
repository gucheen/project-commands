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

    local selected status
    selected=$(command pc "$@")
    status=$?
    if [[ ${status} -ne 0 || -z ${selected} ]]; then
        return "${status}"
    fi
    print -z -- "${selected}"
}

_pc_zsh_widget() {
    local selected status
    selected=$(command pc)
    status=$?
    if [[ ${status} -eq 0 && -n ${selected} ]]; then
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
                'fish:输出 Fish 集成脚本'
                'bash:输出 Bash 集成脚本'
                'pwsh:输出 PowerShell 7 集成脚本'
                'zsh:输出 Zsh 集成脚本'
                '--no-bind:不注册默认快捷键'
                '-h:显示帮助'
                '--help:显示帮助'
            )
        else
            opts=(
                '-g:使用全局命令库'
                '--global:使用全局命令库'
                '-p:使用当前 Git 项目的命令库'
                '--project:使用当前 Git 项目的命令库'
                '-e:编辑所选命令库'
                '--edit:编辑所选命令库'
                '-V:显示版本'
                '--version:显示版本'
                '-h:显示帮助'
                '--help:显示帮助'
                'init:输出 Shell 集成脚本'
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
