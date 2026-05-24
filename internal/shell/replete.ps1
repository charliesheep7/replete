# replete shell integration for PowerShell (PSReadLine)
#
# To activate, add to your $PROFILE:
#   Invoke-Expression (& replete init)

Set-PSReadLineKeyHandler -Key '{{.Hotkey}}' -ScriptBlock {
    $buffer = $null
    $cursor = $null
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$buffer, [ref]$cursor)

    if ([string]::IsNullOrEmpty($buffer)) { return }

    # 'replete pick' drives the whole interactive fzf picker itself and prints
    # the resulting command line on stdout. When the accepted token takes a
    # required argument, a second output line of the form SELECT:start:end is
    # appended so the widget can select the placeholder for immediate replacement.
    $lines = & replete pick $buffer --cursor-position $cursor < /dev/tty
    $exitCode = $LASTEXITCODE

    # Exit code 2 means replete could not find any help text. Queue a man
    # invocation in the buffer so the user can confirm it with Enter.
    if ($exitCode -eq 2) {
        $cmd = ($buffer -split '\s+')[0]
        [Microsoft.PowerShell.PSConsoleReadLine]::RevertLine()
        [Microsoft.PowerShell.PSConsoleReadLine]::Insert("man $cmd")
        return
    }

    if ($null -ne $lines -and $lines.Count -gt 0) {
        $bufLine = $lines[0]
        $metaLine = if ($lines.Count -gt 1) { $lines[1] } else { "" }

        [Microsoft.PowerShell.PSConsoleReadLine]::RevertLine()
        [Microsoft.PowerShell.PSConsoleReadLine]::Insert($bufLine)

        if ($metaLine -match '^SELECT:(\d+):(\d+)$') {
            $selStart = [int]$Matches[1]
            $selEnd   = [int]$Matches[2]
            [Microsoft.PowerShell.PSConsoleReadLine]::SetCursorPosition($selStart)
            $selLen = $selEnd - $selStart
            for ($i = 0; $i -lt $selLen; $i++) {
                [Microsoft.PowerShell.PSConsoleReadLine]::SelectForwardChar()
            }
        }
    }
}
