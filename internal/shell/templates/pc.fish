function __pc_is_passthrough
    if set -q argv[1]; and test "$argv[1]" = init
        return 0
    end
    for arg in $argv
        switch "$arg"
            case -e --edit -h --help -V --version
                return 0
            case '-*'
                if not string match -q -- '--*' "$arg"; and string match -rq -- '[ehV]' "$arg"
                    return 0
                end
        end
    end
    return 1
end

function pc --description '选择或编辑项目与全局个人命令库'
    if __pc_is_passthrough $argv; or not isatty stdout
        command pc $argv
        return $status
    end

    set -l selected (command pc $argv)
    or return $status
    if test -z "$selected"
        return 0
    end
    commandline -r -- "$selected"
    or return $status
    commandline -f repaint
    return $status
end

complete -c pc -f
complete -c pc -n 'not __fish_seen_subcommand_from init' -s g -l global -d '使用全局命令库'
complete -c pc -n 'not __fish_seen_subcommand_from init' -s p -l project -d '使用当前 Git 项目的命令库'
complete -c pc -n 'not __fish_seen_subcommand_from init' -s e -l edit -d '编辑所选命令库'
complete -c pc -n 'not __fish_seen_subcommand_from init' -s V -l version -d '显示版本'
complete -c pc -n 'not __fish_seen_subcommand_from init' -s h -l help -d '显示帮助'
complete -c pc -n 'not __fish_seen_subcommand_from init' -a init -d '输出 Shell 集成脚本'
complete -c pc -n '__fish_seen_subcommand_from init' -a 'fish bash pwsh zsh' -d '目标 Shell'
complete -c pc -n '__fish_seen_subcommand_from init' -l no-bind -d '不注册默认快捷键'

# >>> pc-bind >>>
if status is-interactive
    bind alt-P pc
    bind -M insert alt-P pc
end
# <<< pc-bind <<<
