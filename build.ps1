[CmdletBinding()]
param([switch]$Public)
$ErrorActionPreference = 'Stop'
$total = [Diagnostics.Stopwatch]::StartNew()
Set-Location -LiteralPath $PSScriptRoot

function Show-BuildProgress([int]$rootId) {
    $processes = Get-CimInstance Win32_Process -Property ProcessId,ParentProcessId,Name,KernelModeTime,UserModeTime,WriteTransferCount -OperationTimeoutSec 3
    $tree = @($processes.Where({ $_.ProcessId -eq $rootId }))
    for ($i = 0; $i -lt $tree.Count; $i++) {
        $p = $tree[$i]
        $id = $p.ProcessId
        $tree += $processes.Where({ $_.ParentProcessId -eq $id -and $_.ProcessId -ne $rootId })
        $live = Get-Process -Id $id -ErrorAction SilentlyContinue
        if (-not $live) { continue }
        $name = $p.Name
        if ($name -eq 'go.exe' -and $live.CommandLine -match '\s(tool|list|build|env)\b') { $name += " $($Matches[1])" }
        $cpu = ($p.KernelModeTime + $p.UserModeTime) / 1e7
        $waits = $live.Threads | Where-Object ThreadState -eq 'Wait' | Group-Object WaitReason | ForEach-Object { "$($_.Name):$($_.Count)" }
        Write-Host ('  {0} PID={1} CPU={2:F2}s written={3} waits=[{4}]' -f $name,$id,$cpu,$p.WriteTransferCount,($waits -join ', '))
    }
}

$go = Get-Command go -ErrorAction SilentlyContinue
if (-not $go) {
    $env:PATH = (Join-Path $env:ProgramFiles 'Go/bin') + ';' + $env:PATH
    $go = Get-Command go -ErrorAction Stop
}
$config = Get-Content -Raw -LiteralPath mygo.json | ConvertFrom-Json
$label = "$($config.name)-v$($config.version)"
$env:GOFLAGS = '-mod=readonly'
Remove-Item Env:MYGO_LDFLAGS,Env:MYGO_INSPECTOR -ErrorAction SilentlyContinue
if ($Public) {
    $root = Join-Path $PSScriptRoot 'dist'
    $work = Join-Path $PSScriptRoot 'build'
} else {
    $root = Join-Path $PSScriptRoot '.local/dist'
    $work = Join-Path $PSScriptRoot '.local/build'
    $author = Join-Path $PSScriptRoot '.local/author.txt'
    if (-not [IO.File]::Exists($author)) { throw 'Create .local/author.txt (one UTF-8 line, or blank), then run pwsh -NoProfile -File .\build.ps1.' }
    $encoding = [Text.UTF8Encoding]::new($false,$true)
    try { $line = $encoding.GetString([IO.File]::ReadAllBytes($author)).TrimStart([char]0xfeff) } catch { throw 'Invalid UTF-8 in .local/author.txt.' }
    $line = [regex]::Replace($line,'(?:\r\n|\n|\r)\z','')
    if (-not [string]::IsNullOrWhiteSpace($line) -and $line -match '[\p{Cc}\p{Zl}\p{Zp}]') { throw 'Use one UTF-8 line without control characters in .local/author.txt.' }
    $env:GOFLAGS += ' -tags=portcut_local'
}
$stage = Join-Path $work ([Guid]::NewGuid().ToString('N'))
$null = New-Item -ItemType Directory -Path $stage -Force
$dest = Join-Path $root $label
try {
    $tmp = Join-Path $stage 'tmp'
    $null = New-Item -ItemType Directory -Path $tmp
    $env:TMP = $tmp; $env:TEMP = $tmp
    $env:GOCACHE = Join-Path $work 'go-cache'
    $env:GOCACHEPROG = ''
    Write-Host "[build] $label GOCACHE=$env:GOCACHE"
    $pages = @(& $go.Source list -f '{{.ImportPath}} {{join .Deps " "}}' ./internal/modules/...)
    if ($LASTEXITCODE -ne 0 -or !$pages.Count) { throw 'Cannot inspect work page dependencies.' }
    foreach ($page in $pages) {
        $source, $deps = $page -split ' ', 2
        $module = $source -replace '/internal/modules/.*$', ''
        $owner = $source.Substring($module.Length + '/internal/modules/'.Length).Split('/')[0]
        foreach ($dep in ($deps -split ' ')) {
            if ($dep.StartsWith("$module/internal/modules/") -and
                $dep -ne "$module/internal/modules/$owner" -and !$dep.StartsWith("$module/internal/modules/$owner/")) {
                throw "Cross-page dependency: $source -> $dep"
            }
        }
    }
    Write-Host '[build] Work page dependency boundaries verified.'
    $compile = [Diagnostics.Stopwatch]::StartNew()
    $start = [Diagnostics.ProcessStartInfo]::new($go.Source)
    $start.UseShellExecute = $false
    $start.WorkingDirectory = $PSScriptRoot
    foreach ($arg in 'tool','mygo','build','-platform','windows/amd64','-skip-installer','-o',$stage) {
        $start.ArgumentList.Add($arg)
    }
    $proc = [Diagnostics.Process]::Start($start)
    try {
        while (-not $proc.WaitForExit(30000)) {
            Write-Host ('[build] MyGo running for {0:F1}s' -f $compile.Elapsed.TotalSeconds)
            try { Show-BuildProgress $proc.Id } catch { Write-Warning "Progress unavailable: $_" }
        }
        if ($proc.ExitCode -ne 0) { throw "MyGo build failed (exit $($proc.ExitCode))." }
    } finally {
        if (-not $proc.HasExited) { $proc.Kill($true); $proc.WaitForExit() }
        $proc.Dispose()
        Write-Host ('[build] MyGo elapsed: {0:F2}s' -f $compile.Elapsed.TotalSeconds)
    }
    $publish = [Diagnostics.Stopwatch]::StartNew()
    $pkg = Join-Path $stage 'windows-amd64'
    $binary = "$($config.name).exe"
    $entries = @(Get-ChildItem -LiteralPath $pkg -Force)
    if (-not [IO.File]::Exists((Join-Path $pkg $binary)) -or
        @($entries | Where-Object { $_.PSIsContainer -or $_.Name -notin @($binary,'.mygo-files') }).Count) { throw 'Unexpected MyGo package contents; do not discard potential runtime dependencies.' }
    $delivery = Join-Path $stage 'delivery'
    $null = New-Item -ItemType Directory -Path $delivery
    [IO.File]::Move((Join-Path $pkg $binary),(Join-Path $delivery "$label.exe"))
    $null = New-Item -ItemType Directory -Path $root -Force
    $old = Join-Path $stage 'previous'
    if (Test-Path -LiteralPath $dest) {
        if ((Get-Item -LiteralPath $dest -Force).Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Unexpected link at $dest" }
        foreach ($item in Get-ChildItem -LiteralPath $dest -Recurse -Force) {
            $rel = [IO.Path]::GetRelativePath($dest,$item.FullName)
            if (($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -or $item.PSIsContainer -or $rel -cne "$label.exe") { throw "Unexpected item in output; move it first: $rel" }
        }
        [IO.Directory]::Move($dest,$old)
    }
    try { [IO.Directory]::Move($delivery,$dest) } catch { if ([IO.Directory]::Exists($old)) { [IO.Directory]::Move($old,$dest) }; throw }
    Write-Host (Join-Path $dest "$label.exe")
    Write-Host ('[build] Publish: {0:F2}s' -f $publish.Elapsed.TotalSeconds)
} finally {
    if ((Test-Path -LiteralPath (Join-Path $stage 'previous')) -and -not (Test-Path -LiteralPath $dest)) { Write-Warning "Previous build retained in $stage" }
    elseif (Test-Path -LiteralPath $stage) { Remove-Item -LiteralPath $stage -Recurse -Force }
    Write-Host ('[build] Total: {0:F2}s' -f $total.Elapsed.TotalSeconds)
}
