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

function pc --description 'Pick or edit project and global personal commands'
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
complete -c pc -n 'not __fish_seen_subcommand_from init' -s g -l global -d 'Use the global command library'
complete -c pc -n 'not __fish_seen_subcommand_from init' -s p -l project -d 'Use the current Git project command library'
complete -c pc -n 'not __fish_seen_subcommand_from init' -s e -l edit -d 'Edit the selected command library'
complete -c pc -n 'not __fish_seen_subcommand_from init' -s V -l version -d 'Show version'
complete -c pc -n 'not __fish_seen_subcommand_from init' -s h -l help -d 'Show help'
complete -c pc -n 'not __fish_seen_subcommand_from init' -a init -d 'Output shell integration script'
complete -c pc -n '__fish_seen_subcommand_from init' -a 'fish bash pwsh zsh' -d 'Target shell'
complete -c pc -n '__fish_seen_subcommand_from init' -l no-bind -d 'Skip default keybindings'

# >>> pc-bind >>>
if status is-interactive
    bind alt-P pc
    bind -M insert alt-P pc
end
# <<< pc-bind <<<
