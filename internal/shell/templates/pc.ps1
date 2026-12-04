function global:__pc_resolve_binary {
    $cmd = Get-Command -Name 'pc' -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($null -eq $cmd) {
        throw 'pc: executable not found in PATH.'
    }
    return $cmd.Source
}

function global:__pc_capture {
    param([string[]]$Arguments)
    $bin = __pc_resolve_binary
    $prevEncoding = [Console]::OutputEncoding
    try {
        [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
        $lines = & $bin @Arguments
        $code = $LASTEXITCODE
    } finally {
        [Console]::OutputEncoding = $prevEncoding
    }
    $text = ''
    if ($null -ne $lines) {
        $text = (($lines | ForEach-Object { $_.ToString() }) -join "`n").TrimEnd("`r", "`n")
    }
    return @{
        ExitCode = $code
        Command  = $text
    }
}

Register-ArgumentCompleter -Native -CommandName @('pc', 'pc.exe') -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $elements = $commandAst.CommandElements
    $options = if ($elements.Count -ge 2 -and $elements[1].Extent.Text -eq 'init') {
        @(
            @('fish', 'Generate Fish integration script'),
            @('bash', 'Generate Bash integration script'),
            @('pwsh', 'Generate PowerShell 7 integration script'),
            @('zsh', 'Generate Zsh integration script'),
            @('--no-bind', 'Do not register default keybindings'),
            @('--help', 'Show help')
        )
    } else {
        @(
            @('--global', 'Use the global command library'),
            @('-g', 'Use the global command library'),
            @('--project', 'Use the current Git project command library'),
            @('-p', 'Use the current Git project command library'),
            @('--edit', 'Edit the selected command library'),
            @('-e', 'Edit the selected command library'),
            @('--version', 'Show version'),
            @('-V', 'Show version'),
            @('--help', 'Show help'),
            @('-h', 'Show help'),
            @('init', 'Generate shell integration script')
        )
    }
    foreach ($item in $options) {
        if ($item[0] -like "$wordToComplete*") {
            [System.Management.Automation.CompletionResult]::new($item[0], $item[0], 'ParameterValue', $item[1])
        }
    }
}

# >>> pc-bind >>>
if (Get-Module -Name PSReadLine) {
    Set-PSReadLineKeyHandler -Chord 'Alt+P' -BriefDescription 'ProjectCommands' -LongDescription 'Pick a command from project or global library and insert it into the command line' -ScriptBlock {
        param($key, $arg)
        $res = __pc_capture -Arguments @()
        if ($res.ExitCode -eq 0 -and -not [string]::IsNullOrEmpty($res.Command)) {
            $line = $null
            $cursor = $null
            [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
            [Microsoft.PowerShell.PSConsoleReadLine]::Replace(0, $line.Length, $res.Command)
        }
        [Microsoft.PowerShell.PSConsoleReadLine]::InvokePrompt()
    }

    Set-PSReadLineKeyHandler -Chord 'Enter' -BriefDescription 'ProjectCommandsAcceptLine' -LongDescription 'Insert selected pc command directly into the command line' -ScriptBlock {
        param($key, $arg)
        $line = $null
        $cursor = $null
        [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
        if ($line -match '^\s*pc(?:\s+(?:-g|--global|-p|--project))?\s*$') {
            $tokens = $line.Trim() -split '\s+'
            $pcArgs = if ($tokens.Count -gt 1) { [string[]]$tokens[1..($tokens.Count - 1)] } else { [string[]]@() }
            $res = __pc_capture -Arguments $pcArgs
            if ($res.ExitCode -eq 0 -and -not [string]::IsNullOrEmpty($res.Command)) {
                [Microsoft.PowerShell.PSConsoleReadLine]::Replace(0, $line.Length, $res.Command)
            } else {
                [Microsoft.PowerShell.PSConsoleReadLine]::Replace(0, $line.Length, '')
            }
            [Microsoft.PowerShell.PSConsoleReadLine]::InvokePrompt()
            return
        }
        [Microsoft.PowerShell.PSConsoleReadLine]::AcceptLine()
    }
}
# <<< pc-bind <<<
