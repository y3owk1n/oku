# Runs the real oku.exe on Windows against real releases on GitHub, GitLab and
# gitea.com, in throwaway directories. Each check throws on failure, which fails the job.
$ErrorActionPreference = 'Stop'
$repoRoot = (Get-Location).Path

$root = Join-Path $env:RUNNER_TEMP 'oku-live'
$env:XDG_CONFIG_HOME = Join-Path $root 'config'
$env:XDG_DATA_HOME = Join-Path $root 'data'
$env:XDG_CACHE_HOME = Join-Path $root 'cache'
$oku = Join-Path $root 'oku.exe'

New-Item -ItemType Directory -Force $root | Out-Null
go build -o $oku ./cmd/oku
if ($LASTEXITCODE -ne 0) { throw 'go build failed' }

# The checkout has an oku.toml, which would make every command below act on
# that project and not on the global profile.
Set-Location $root

function Check($what, [scriptblock]$test) {
    if (-not (& $test)) { throw "FAILED: $what" }
    Write-Host "ok: $what"
}

function Oku {
    & $oku @args
    if ($LASTEXITCODE -ne 0) { throw "oku $args exited with $LASTEXITCODE" }
}

$bin = Join-Path $env:XDG_DATA_HOME 'oku\profiles\global\current\bin'

Oku add github:BurntSushi/ripgrep
Check 'the profile has a shim and its spec file' {
    (Test-Path "$bin\rg.exe") -and (Test-Path "$bin\rg.shim")
}
Check 'current is a junction, not a symlink' {
    (Get-Item (Split-Path $bin)).LinkType -eq 'Junction'
}
Check 'bin is a junction to the links that generations share' {
    ((Get-Item $bin).LinkType -eq 'Junction') -and ((Get-Item $bin).Target -match '\\trees\\')
}

$version = & "$bin\rg.exe" --version
Check 'B80: the shim passes arguments and stdout through' { $version -match '^ripgrep \d' }

# The store's bin holds rg.exe and the spec beside it. oku run takes the one
# program, not the spec, and starts the file the spec names.
$ran = (& $oku run github:BurntSushi/ripgrep -- --version) -join ' '
Check 'B432: run starts the one program of a package and not its spec' { $ran -match '^ripgrep \d' }

$whichRg = (& $oku which rg) -join "`n"
Check 'which names the package of a shim and the file it runs' {
    ($whichRg -match 'ripgrep') -and ($whichRg -match '\\store\\ripgrep-') -and ($whichRg -notmatch 'not from oku')
}

$found = 'needle in a haystack' | & "$bin\rg.exe" needle
Check 'B80: the shim passes stdin through' { $found -match 'needle' }

'nothing here' | & "$bin\rg.exe" needle | Out-Null
Check 'B80: the shim passes the exit code through' { $LASTEXITCODE -eq 1 }

Push-Location $env:RUNNER_TEMP
$elsewhere = & "$bin\rg.exe" --version
Pop-Location
Check 'the shim works from another directory' { $elsewhere -match '^ripgrep \d' }

Oku add github:sharkdp/fd
Check 'a second generation holds both programs' {
    (Test-Path "$bin\rg.exe") -and (Test-Path "$bin\fd.exe")
}

$asJson = (& $oku list --json) -join "`n" | ConvertFrom-Json
Check 'list --json parses, and names both packages with their store paths' {
    ($asJson.Count -eq 2) -and ($asJson[0].name -eq 'fd') -and
    ($asJson[1].store_path -like '*store*ripgrep-*')
}

Oku sync
Oku update
Check 'sync and update keep both programs' {
    (Test-Path "$bin\rg.exe") -and (Test-Path "$bin\fd.exe")
}

Oku rollback
Check 'rollback takes fd away and keeps rg' {
    (Test-Path "$bin\rg.exe") -and -not (Test-Path "$bin\fd.exe")
}
$profileDir = Join-Path $env:XDG_DATA_HOME 'oku\profiles\global'
Check 'a switch of generation leaves no spare junction' {
    -not (Test-Path "$profileDir\current.tmp") -and -not (Test-Path "$profileDir\current.old")
}

# This script holds the lock the way another oku would, on the byte oku locks.
$busy = [IO.File]::Open((Join-Path $env:XDG_DATA_HOME 'oku\busy'), 'OpenOrCreate', 'ReadWrite', 'ReadWrite')
$busy.Lock(1GB, 1)
$waitLog = Join-Path $root 'wait.log'
$waiter = Start-Process $oku -ArgumentList 'gc', '--dry-run' -NoNewWindow -PassThru -RedirectStandardError $waitLog
$null = $waiter.Handle # without it ExitCode stays empty
Start-Sleep -Seconds 2
Check 'a second oku waits while another one holds the lock' { -not $waiter.HasExited }
$busy.Unlock(1GB, 1)
$busy.Close()
$waiter.WaitForExit()
Check 'it says what it waits for, and runs once the lock is free' {
    ($waiter.ExitCode -eq 0) -and ((Get-Content $waitLog -Raw) -match 'waiting for')
}

$generations = & $oku generations
Check 'generations marks the active one' { @($generations | Where-Object { $_ -match '^\* ' }).Count -eq 1 }

Oku remove ripgrep
Check 'remove takes the shim away' { -not (Test-Path "$bin\rg.exe") }

Oku gc --keep 1
$listed = & $oku list
Check 'list no longer shows ripgrep' { ($listed -join "`n") -notmatch 'ripgrep' }

# An API answer holds one line of JSON and the answer packed with zstd, and
# gc --cache deletes one that no command has read for 30 days (B384).
$answers = Join-Path $env:XDG_CACHE_HOME 'oku\api'
$answer = Get-ChildItem -File $answers | Select-Object -First 1
Check 'an API answer names the length of the answer it packed' {
    (Get-Content -TotalCount 1 $answer.FullName) -match '"bytes":\s*\d+'
}
$answer.LastWriteTime = (Get-Date).AddDays(-31)
$pruned = (Oku gc --cache) -join "`n"
Check 'gc --cache deletes an answer no command read for a month' {
    ($pruned -match 'from the API cache') -and -not (Test-Path $answer.FullName)
}

# The PowerShell hook, with a project that needs fd.
$project = Join-Path $root 'project'
New-Item -ItemType Directory -Force $project | Out-Null
Set-Content (Join-Path $project 'oku.toml') @'
[packages]
fd = "github:sharkdp/fd"

[[env.file]]
path = ".env"

[env]
STAGE = "dev"
PATH = { prepend = ["scripts"] }
'@
Set-Content (Join-Path $project '.env') "REGION=`"eu west`"`n"
$env:PATH = "$root;$env:PATH"
$env:STAGE = 'mine'

Set-Location $project
Oku sync
Oku allow
# exec finds fd.exe in the project's bin, with no hook in this shell yet.
$fdVersion = & $oku exec fd --version
Check 'exec runs a program of the project by its name without .exe' { $fdVersion -match '^fd \d' }
Set-Location $root

# The profile's bin is on PATH already, behind the system's directories, as in
# a shell that another one started. The hook moves it to the front, once.
$env:PATH = "$env:PATH$([IO.Path]::PathSeparator)$bin"
Invoke-Expression ((& oku hook pwsh) -join [Environment]::NewLine)
Invoke-Expression ((& oku hook pwsh) -join [Environment]::NewLine)
Check 'B82: the hook wrapped the prompt' { Test-Path Function:\_oku_prompt }
$entries = $env:PATH -split [IO.Path]::PathSeparator
Check 'B82: the hook puts the profile bin first on PATH, once' {
    ($entries[0] -eq $bin) -and (@($entries | Where-Object { $_ -eq $bin }).Count -eq 1)
}

prompt | Out-Null
Check 'B82: outside the project fd is not on PATH' { -not (Get-Command fd -ErrorAction SilentlyContinue) }

Set-Location $project
cmd /c exit 7
prompt | Out-Null
Check 'B82: the prompt keeps LASTEXITCODE' { $LASTEXITCODE -eq 7 }
Check 'B82: inside the project fd comes from the project profile' {
    (Get-Command fd).Source -like '*profiles*project-*'
}
$fdVersion = & fd --version
Check 'fd runs through its shim' { $fdVersion -match '^fd \d' }
Check 'B82: inside the project its [env] applies' {
    ($env:STAGE -eq 'dev') -and ($env:REGION -eq 'eu west') -and
    (($env:PATH -split ';')[0] -eq (Join-Path $project 'scripts'))
}

Set-Location $root
prompt | Out-Null
Check 'B82: leaving the project takes fd away again' { -not (Get-Command fd -ErrorAction SilentlyContinue) }
Check 'B82: leaving the project restores STAGE and drops its PATH entry' {
    ($env:STAGE -eq 'mine') -and (-not $env:REGION) -and
    (($env:PATH -split ';') -notcontains (Join-Path $project 'scripts'))
}

# A second fd comes after the profile on PATH, as a global npm package would.
# The shell runs the profile's fd first. After oku removes fd, the next prompt
# makes fd run the second one. After oku adds it back, the profile's fd runs again.
$other = Join-Path $root 'other'
New-Item -ItemType Directory -Force $other | Out-Null
Set-Content (Join-Path $other 'fd.cmd') '@echo other fd'
$withoutOther = $env:PATH
$env:PATH = "$env:PATH;$other"
& fd --version | Out-Null
Oku remove fd
prompt | Out-Null
$fdVersion = & fd --version
Check 'B82: after remove the next prompt runs the fd behind the profile' { $fdVersion -eq 'other fd' }
Oku add github:sharkdp/fd
prompt | Out-Null
$fdVersion = & fd --version
Check 'B82: after add the next prompt runs the fd of the profile again' { $fdVersion -match '^fd \d' }
$env:PATH = $withoutOther

# doctor, without the profile on PATH and then with it. The hook above already
# put it there, so the first check takes it out again.
$withProfile = $env:PATH
$env:PATH = (($env:PATH -split ';') | Where-Object { $_ -ne $bin }) -join ';'
$diagnosis = (& $oku doctor) -join "`n"
Check 'doctor says that the profile is not on PATH, and exits with 1' {
    ($LASTEXITCODE -eq 1) -and ($diagnosis -match 'is not on PATH') -and
    ($diagnosis -match 'without a sandbox')
}
$env:PATH = $withProfile
Check 'the hook put the profile and oku on PATH' {
    (($env:PATH -split ';') -contains $bin) -and (($env:PATH -split ';') -contains $root)
}
$diagnosis = (& $oku doctor) -join "`n"
Check 'doctor finds no problem once the profile is on PATH' {
    ($LASTEXITCODE -eq 0) -and ($diagnosis -match 'is on PATH') -and
    ($diagnosis -match 'points at a file in the store')
}

# profile.ps1 is the profile every host reads, and $PROFILE does not name it.
# The line written here carries the oku.exe name, as the Windows line does.
$allHosts = $PROFILE.CurrentUserAllHosts
$hookLine = "if (Test-Path `"$oku`") { Invoke-Expression ((& `"$oku`" hook pwsh) -join [Environment]::NewLine) }"
$keptAllHosts = if (Test-Path $allHosts) { Get-Content -Raw $allHosts } else { $null }
New-Item -Force -ItemType File $allHosts | Out-Null
try {
    Set-Content $allHosts $hookLine
    $diagnosis = (& $oku doctor) -join "`n"
    Check 'doctor finds the hook line in profile.ps1, written with the oku.exe name' {
        ($diagnosis -match 'the shell hook line is in') -and
        ($diagnosis -match [regex]::Escape($allHosts))
    }

    Set-Content $allHosts "# $hookLine"
    $diagnosis = (& $oku doctor) -join "`n"
    Check 'doctor ignores a commented hook line' {
        $diagnosis -match 'no shell hook line found'
    }
}
finally {
    if ($null -eq $keptAllHosts) { Remove-Item -Force $allHosts } else { Set-Content $allHosts $keptAllHosts }
}

# A build from source: a dep, a needs tool, pwsh and cmd steps, and an install.
$fixtures = Join-Path $root 'fixtures'
New-Item -ItemType Directory -Force $fixtures | Out-Null
$greetRef = (Join-Path $fixtures 'greet.toml') -replace '\\', '/'

Set-Content (Join-Path $fixtures 'greet.toml') @'
[package]
name = "greet"
[version]
value = "1.0.0"
[build]
[[build.step]]
run = "New-Item -ItemType Directory -Force '{{prefix}}/share' | Out-Null; Set-Content '{{prefix}}/share/greeting.txt' 'hello from a dep'"
shell = "pwsh"
'@

Set-Content (Join-Path $fixtures 'main.go') @'
package main

import (
	"fmt"
	"os"
)

func main() {
	text, _ := os.ReadFile(os.Args[1])
	fmt.Print(string(text))
}
'@
$mainGo = (Join-Path $fixtures 'main.go') -replace '\\', '/'

# A patch step changes what the program prints.
Set-Content (Join-Path $fixtures 'greet.patch') @'
diff --git a/main.go b/main.go
--- a/main.go
+++ b/main.go
@@ -8,3 +8,3 @@
 func main() {
 	text, _ := os.ReadFile(os.Args[1])
-	fmt.Print(string(text))
+	fmt.Print("patched: " + string(text))
 }
'@
$patchFile = (Join-Path $fixtures 'greet.patch') -replace '\\', '/'

Set-Content (Join-Path $fixtures 'hello.toml') @"
[package]
name = "hello"
[version]
value = "1.0.0"
[build]
needs = ["go"]
deps = [{ ref = "$greetRef" }]
[[build.step]]
run = "Copy-Item '$mainGo' main.go; Set-Content go.mod 'module hello'; Copy-Item (Join-Path `$env:SystemRoot 'Fonts/arial.ttf') OkuLive.ttf"
shell = "pwsh"
[[build.step]]
run = "Copy-Item '$patchFile' greet.patch"
shell = "pwsh"
[[build.step]]
patch = { file = "greet.patch" }
[[build.step]]
run = "echo home=%USERPROFILE% > where.txt && go build -o hello.exe ."
shell = "cmd"
[[build.step]]
install = { bin = ["hello.exe"], share = ["where.txt"], font = ["OkuLive.ttf"], app = [{ path = "hello.exe", name = "Oku Hello" }] }
"@

Set-Location $root

# oku run builds the package, starts its app with the arguments after "--", and
# installs nothing (B388, B392). The add below reuses what it put in the store.
$mine = Join-Path $root 'mine.txt'
Set-Content $mine 'from run'
$ranText = (& $oku run (Join-Path $fixtures 'hello.toml') --yes -- $mine) -join ' '
$helloShortcut = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\oku-oku-hello.lnk'
Check 'run starts the app of a package it does not install' {
    ($ranText -match 'patched: from run') -and
    -not (Test-Path $helloShortcut) -and -not (Test-Path "$bin\hello.exe")
}

Oku add (Join-Path $fixtures 'hello.toml') --yes --verbose
$shimSpec = Get-Content "$bin\hello.shim"
Check 'the shim leaves the build dep off PATH' {
    ($shimSpec -join "`n") -notmatch 'dir = .*greet-1\.0\.0-'
}

$greeting = Get-ChildItem "$env:XDG_DATA_HOME\oku\store\greet-*\share\greeting.txt"
$said = & "$bin\hello.exe" $greeting.FullName
Check 'the built program runs, reads the dep, and has the patch' {
    ($said -join ' ') -match 'patched: hello from a dep'
}

$where = Get-Content (Get-ChildItem "$env:XDG_DATA_HOME\oku\store\hello-*\share\where.txt").FullName
Check 'the build saw a scratch home, not the real profile' {
    ($where -match 'oku-build-') -and ($where -notmatch [regex]::Escape($env:USERPROFILE))
}

# A build takes its shell from its own PATH, never from oku's. The runner has
# Git's sh on PATH, so a sh step builds only once needs names sh (B551).
Get-Command sh | Out-Null
$shBuild = @'
[package]
name = "shstep"
[version]
value = "1.0.0"
[build]
{0}
[[build.step]]
run = "echo hi > out.txt"
shell = "sh"
[[build.step]]
install = { share = ["out.txt"] }
'@
Set-Content (Join-Path $fixtures 'shstep.toml') ($shBuild -replace '\{0\}', '')
$refused = (& $oku manifest test (Join-Path $fixtures 'shstep.toml') --yes 2>&1) -join "`n"
Check 'B551: a build does not run the sh on oku''s own PATH' {
    ($LASTEXITCODE -ne 0) -and ($refused -match 'needs sh, which is not among the build''s tools')
}

Set-Content (Join-Path $fixtures 'shstep.toml') ($shBuild -replace '\{0\}', 'needs = ["sh"]')
Oku manifest test (Join-Path $fixtures 'shstep.toml') --yes

# The app and the font of that package, for the current user.
$shortcut = $helloShortcut
$font = Join-Path $env:LOCALAPPDATA 'Microsoft\Windows\Fonts\OkuLive.ttf'
$fontsKey = 'HKCU:\Software\Microsoft\Windows NT\CurrentVersion\Fonts'

Check 'the Start Menu has a shortcut to the program in the store' {
    (Test-Path $shortcut) -and
    ((New-Object -ComObject WScript.Shell).CreateShortcut($shortcut).TargetPath -like '*store*hello-1.0.0-*hello.exe')
}
Check 'the font is in the user font folder and in the registry' {
    (Test-Path $font) -and ((Get-ItemProperty $fontsKey).'oku OkuLive.ttf' -eq $font)
}
# NTFS cannot clone a file, so the font is a plain copy of the one in the store:
# the same bytes, and no link to it (B379). Windows keeps a registered font open,
# so nothing here writes to it.
Check 'the font is a copy of its own, not a link into the store' {
    $stored = Get-ChildItem -Recurse -Filter OkuLive.ttf (Join-Path $env:XDG_DATA_HOME 'oku\store') |
        Select-Object -First 1
    (-not (Get-Item $font).LinkType) -and
    ((Get-FileHash $font).Hash -eq (Get-FileHash $stored.FullName).Hash)
}

Oku remove hello
Check 'remove takes the shortcut, the font and its registry value away' {
    -not (Test-Path $shortcut) -and -not (Test-Path $font) -and
    -not ((Get-ItemProperty $fontsKey).PSObject.Properties.Name -contains 'oku OkuLive.ttf')
}

# The package comes back, so that uninstall has an app and a font to remove.
Oku add (Join-Path $fixtures 'hello.toml') --yes
Check 'adding the package again brings the shortcut and the font back' {
    (Test-Path $shortcut) -and (Test-Path $font)
}

# A service, which oku runs as a scheduled task of the current user.
Set-Content (Join-Path $fixtures 'ticker.go') @'
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	fmt.Println("started with PORT=" + os.Getenv("PORT") + " and " + os.Args[1])
	time.Sleep(10 * time.Minute)
}
'@
$tickerGo = (Join-Path $fixtures 'ticker.go') -replace '\\', '/'

Set-Content (Join-Path $fixtures 'ticker.toml') @"
[package]
name = "ticker"
[version]
value = "1.0.0"
[build]
needs = ["go"]
[[build.step]]
run = "Copy-Item '$tickerGo' main.go; Set-Content go.mod 'module ticker'; go build -o ticker.exe ."
shell = "pwsh"
[[build.step]]
install = { bin = ["ticker.exe"] }
[[service]]
name = "ticker"
command = "bin/ticker.exe"
args = ["--data"]
env = { PORT = "8080" }
restart = "on-failure"
"@

function ServiceStatus { (& $oku service status ticker) -join ' ' }

Oku add (Join-Path $fixtures 'ticker.toml') --yes --service
Start-Sleep -Seconds 3
Check 'an enabled service is running' { (ServiceStatus) -match 'running' -and (ServiceStatus) -match 'starts at login' }
Check 'its task has a logon trigger and runs with the least rights' {
    $task = Get-ScheduledTask -TaskName 'oku-ticker'
    ($task.Triggers.Count -eq 1) -and ($task.Principal.RunLevel -eq 'Limited')
}
$logs = (& $oku service logs ticker) -join ' '
Check 'the program got its arguments and environment, and its output is in the log' {
    $logs -match 'started with PORT=8080 and --data'
}

Oku service stop ticker
Start-Sleep -Seconds 2
Check 'stop stops the task and the program' {
    (ServiceStatus) -match 'stopped' -and -not (Get-Process ticker -ErrorAction SilentlyContinue)
}
Oku service start ticker
Start-Sleep -Seconds 3
Check 'start starts it again' { (ServiceStatus) -match 'running' }

Oku remove ticker
Check 'remove deletes the task' { -not (Get-ScheduledTask -TaskName 'oku-ticker' -ErrorAction SilentlyContinue) }
Start-Sleep -Seconds 2
Check 'remove stops the program' { -not (Get-Process ticker -ErrorAction SilentlyContinue) }

# A job, which runs on its schedule and ends on its own.
Set-Content (Join-Path $fixtures 'job.go') @'
package main

import "fmt"

func main() { fmt.Println("job ran") }
'@
$jobGo = (Join-Path $fixtures 'job.go') -replace '\\', '/'

Set-Content (Join-Path $fixtures 'job.toml') @"
[package]
name = "job"
[version]
value = "1.0.0"
[build]
needs = ["go"]
[[build.step]]
run = "Copy-Item '$jobGo' main.go; Set-Content go.mod 'module job'; go build -o job.exe ."
shell = "pwsh"
[[build.step]]
install = { bin = ["job.exe"] }
[[service]]
name = "job"
command = "bin/job.exe"
schedule = { every = "15m" }
"@

function JobStatus { (& $oku service status job) -join ' ' }

Oku add (Join-Path $fixtures 'job.toml') --yes --service
Check 'an enabled job is idle and says when it runs' { (JobStatus) -match 'idle' -and (JobStatus) -match 'runs every 15m' }
Check 'its task repeats every 15 minutes' {
    $task = Get-ScheduledTask -TaskName 'oku-job'
    ($task.Triggers.Count -eq 1) -and ($task.Triggers[0].Repetition.Interval -eq 'PT15M')
}
Oku service start job
Start-Sleep -Seconds 3
Check 'start runs the job once now' { ((& $oku service logs job) -join ' ') -match 'job ran' }

Oku remove job
Check 'remove deletes the job task' { -not (Get-ScheduledTask -TaskName 'oku-job' -ErrorAction SilentlyContinue) }

# System scope: an app, a font and a service for the whole machine. The runner is
# already an administrator, so oku runs the privileged step directly.
Set-Content (Join-Path $fixtures 'sysdemo.toml') @"
[package]
name = "sysdemo"
[version]
value = "1.0.0"
[build]
needs = ["go"]
[[build.step]]
run = "Copy-Item '$tickerGo' main.go; Set-Content go.mod 'module sysdemo'; go build -o sysdemo.exe .; Copy-Item (Join-Path `$env:SystemRoot 'Fonts/arial.ttf') OkuSystem.ttf"
shell = "pwsh"
[[build.step]]
install = { bin = ["sysdemo.exe"], font = ["OkuSystem.ttf"], app = [{ path = "sysdemo.exe", name = "Oku System Demo" }] }
[[service]]
name = "sysdemo"
command = "bin/sysdemo.exe"
args = ["--system"]
env = { PORT = "9090" }
"@

$sysShortcut = Join-Path $env:ProgramData 'Microsoft\Windows\Start Menu\Programs\oku-oku-system-demo.lnk'
$sysFont = Join-Path $env:SystemRoot 'Fonts\OkuSystem.ttf'
$sysFontsKey = 'HKLM:\Software\Microsoft\Windows NT\CurrentVersion\Fonts'

$asked = ('y' | & $oku add (Join-Path $fixtures 'sysdemo.toml') --yes --system --service 2>&1) -join "`n"
if ($LASTEXITCODE -ne 0) { throw "oku add --system failed: $asked" }
Check 'add --system names what it writes before it writes it' {
    ($asked -match 'administrator rights') -and ($asked -match [regex]::Escape($sysFont))
}
Start-Sleep -Seconds 3
Check 'the shortcut and the font are in the machine-wide places' {
    (Test-Path $sysShortcut) -and (Test-Path $sysFont) -and
    ((Get-ItemProperty $sysFontsKey).'oku OkuSystem.ttf' -eq $sysFont)
}
# The store belongs to the user, so a system service runs as the user.
Check 'the service task runs as the user from boot' {
    $task = Get-ScheduledTask -TaskName 'oku-sysdemo'
    ($task.Principal.UserId -match [regex]::Escape($env:USERNAME)) -and ($task.Principal.LogonType -eq 'S4U') -and
    ($task.Triggers[0].CimClass.CimClassName -eq 'MSFT_TaskBootTrigger')
}
Check 'the program runs as the user' {
    (Get-Process sysdemo -IncludeUserName).UserName -match [regex]::Escape($env:USERNAME)
}
Check 'its log is in the user''s data directory' {
    (Get-Content (Join-Path $env:XDG_DATA_HOME 'oku\logs\sysdemo.log')) -match 'PORT=9090 and --system'
}
Check 'only SYSTEM, Administrators and the user can write the service definitions' {
    $acl = Get-Acl (Join-Path $env:ProgramData 'oku\services')
    $acl.AreAccessRulesProtected -and -not ($acl.Access | Where-Object { $_.IdentityReference -match 'Users$' })
}

# run_as = "root" makes it a SYSTEM task, and sync --system warns before it.
$list = Join-Path $env:XDG_CONFIG_HOME 'oku\oku.toml'
(Get-Content -Raw $list) -replace 'system = true', 'system = true, run_as = "root"' | Set-Content $list
$rooted = ('y' | & $oku sync --system 2>&1) -join "`n"
if ($LASTEXITCODE -ne 0) { throw "oku sync --system failed: $rooted" }
Start-Sleep -Seconds 3
Check 'run_as = root says so and runs the task as SYSTEM' {
    ($rooted -match 'run_as = "root"') -and ((Get-ScheduledTask -TaskName 'oku-sysdemo').Principal.UserId -eq 'SYSTEM')
}

$left = (& $oku remove sysdemo 2>&1) -join "`n"
Check 'remove without --system leaves system scope alone and says so' {
    ($left -match 'oku sync --system') -and (Test-Path $sysFont) -and
    (Get-ScheduledTask -TaskName 'oku-sysdemo' -ErrorAction SilentlyContinue)
}

$removal = ('y' | & $oku sync --system 2>&1) -join "`n"
Write-Host $removal
Start-Sleep -Seconds 3
Check 'sync --system removes the shortcut' { -not (Test-Path $sysShortcut) }
Check 'sync --system removes the font' { -not (Test-Path $sysFont) }
Check 'sync --system removes the font from the registry' {
    -not ((Get-ItemProperty $sysFontsKey).PSObject.Properties.Name -contains 'oku OkuSystem.ttf')
}
Check 'sync --system removes the task' { -not (Get-ScheduledTask -TaskName 'oku-sysdemo' -ErrorAction SilentlyContinue) }
Check 'sync --system stops the program' { -not (Get-Process sysdemo -ErrorAction SilentlyContinue) }

# The shared store root.
$shared = Join-Path $env:ProgramData 'oku'
Oku setup --system --yes
Check 'setup --system creates the shared root and lets the user write to it' {
    (Test-Path $shared) -and ((Get-Content "$env:XDG_CONFIG_HOME\oku\config.toml") -match 'store_root')
}
Check 'the shared root takes nothing from ProgramData and belongs to Administrators' {
    $acl = Get-Acl $shared
    $acl.AreAccessRulesProtected -and ($acl.Owner -match 'Administrators') -and
    -not ($acl.Access | Where-Object { $_.IdentityReference -match 'Users$' })
}
Oku sync
Check 'sync installs into the shared root' { Get-ChildItem (Join-Path $shared 'store') }

# An .msi download, which oku unpacks with "msiexec /a" and never installs.
Set-Content (Join-Path $fixtures 'gh.toml') @'
[package]
name = "gh"
[version]
value = "2.101.0"
[[artifact]]
match = { os = "windows", arch = "amd64" }
url = "https://github.com/cli/cli/releases/download/v{{version}}/gh_{{version}}_windows_amd64.msi"
sha256 = "9ba92256a431d254706844ee1991f6f4a9559a3c3646ff7ae7fe23724bfaef83"
bin = ["Program Files/GitHub CLI/gh.exe"]
'@

Oku add (Join-Path $fixtures 'gh.toml')
$ghVersion = & "$bin\gh.exe" --version
Check 'a program from an msi runs through its shim' { ($ghVersion -join ' ') -match 'gh version 2\.101\.0' }
# The runner has its own gh in Program Files, so that path proves nothing here.
Check 'the copy of the msi that msiexec leaves behind is gone' {
    -not (Get-ChildItem "$env:XDG_DATA_HOME\oku\store\gh-*\pkg\*.msi")
}

# Two .msi downloads in one sync unpack at once, and Windows Installer runs one
# installation at a time, so oku runs msiexec for one after the other.
$msiProject = Join-Path $root 'msi-project'
New-Item -ItemType Directory -Force $msiProject | Out-Null
$msiRefs = foreach ($name in 'msi-a', 'msi-b') {
    Set-Content (Join-Path $fixtures "$name.toml") @"
[package]
name = "$name"
[version]
value = "2.101.0"
[[artifact]]
match = { os = "windows", arch = "amd64" }
url = "https://github.com/cli/cli/releases/download/v{{version}}/gh_{{version}}_windows_amd64.msi"
sha256 = "9ba92256a431d254706844ee1991f6f4a9559a3c3646ff7ae7fe23724bfaef83"
data = true
"@
    "$name = '$((Join-Path $fixtures "$name.toml") -replace '\\', '/')'"
}
Set-Content (Join-Path $msiProject 'oku.toml') ("[packages]`n" + ($msiRefs -join "`n") + "`n")
Set-Location $msiProject
Oku sync --yes
Set-Location $root
Check 'B288: two .msi downloads unpack in one sync' {
    (Get-Content (Join-Path $msiProject 'oku.lock') -Raw) -match "msi-a[\s\S]*msi-b"
}

# A winget package whose MSI names no command gets the program its moniker
# names, as nvim of Neovim.Neovim, and not one named after the package.
$nvimManifest = (& $oku add winget:Neovim.Neovim --manifest) -join "`n"
Check 'B434: a winget MSI without commands takes the program of its moniker' { $nvimManifest -match 'nvim\.exe' }

# A temporary directory that an ended oku process left, which gc removes.
$ended = Start-Process cmd -ArgumentList '/c', 'exit' -PassThru -Wait -WindowStyle Hidden
$leftover = Join-Path $env:TEMP "oku-build-$($ended.Id)-1"
New-Item -ItemType Directory -Force $leftover | Out-Null
Set-Content (Join-Path $leftover 'half') 'unpacked'
Oku gc
Check 'gc removes a temporary directory that an ended oku process left' { -not (Test-Path $leftover) }

# A .7z download, made by 7-Zip on Windows, so it carries no unix modes.
Set-Content (Join-Path $fixtures 'sevenzip.toml') @'
[package]
name = "sevenzip-extra"
[version]
value = "26.03"
[[artifact]]
match = { os = "windows", arch = "amd64" }
url = "https://github.com/ip7z/7zip/releases/download/{{version}}/7z2603-extra.7z"
sha256 = "191894e6acb3647ffb69ce630479ff318523b2e2b9890aa7f05c1127c2e59b8f"
bin = ["x64/7za.exe"]
'@

Oku add (Join-Path $fixtures 'sevenzip.toml')
$banner = (& "$bin\7za.exe") -join ' '
Check 'a program from a 7z archive runs through its shim' { $banner -match '7-Zip \(a\) 26\.03' }

# Two store paths with the same files. The data file becomes one hard link that
# neither can change. A program keeps its own copy, since Windows refuses to
# delete any link to a running program, and gc must still delete the other path.
foreach ($name in 'share-a', 'share-b') {
    Set-Content (Join-Path $fixtures "$name.toml") @"
[package]
name = "$name"
[version]
value = "1.0.0"
[build]
[[build.step]]
run = "New-Item -ItemType Directory -Force '{{prefix}}/bin' | Out-Null; Copy-Item `$env:SystemRoot/System32/PING.EXE '{{prefix}}/bin/$name.exe'; [IO.File]::WriteAllBytes('{{prefix}}/data.bin', [byte[]]::new(20000))"
shell = "pwsh"
"@
    Oku add (Join-Path $fixtures "$name.toml") --yes
}

# setup --system above moved the store to the shared root.
$store = Join-Path $shared 'store'
$dataB = (Get-Item "$store\share-b-*\data.bin").FullName
$dataLinks = (fsutil hardlink list $dataB) -join "`n"
Check 'two store paths share one data file' { $dataLinks -match 'share-a-' }
Check 'the shared data file is read-only' { (Get-Item $dataB).IsReadOnly }

$programLinks = (fsutil hardlink list (Get-Item "$store\share-b-*\bin\share-b.exe").FullName) -join "`n"
Check 'a program is not shared' { $programLinks -notmatch 'share-a-' }

# Every shim is a hard link of one file, so the old generations hold links to
# the shim that runs. gc moves those aside and deletes them once it has ended.
$pinger = Start-Process "$bin\share-b.exe" -ArgumentList '-n', '30', '127.0.0.1' -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 1
Oku remove share-a
Oku gc --keep 1
Check 'B366: gc deletes a store path while a program of the other one runs' { -not (Test-Path "$store\share-a-*") }
Check 'B366: gc deletes the old generations while a shim runs' {
    @(Get-ChildItem $profileDir -Directory -Filter 'gen-*').Count -eq 1
}
Check 'the shim keeps running' { -not $pinger.HasExited }
# Stopping the shim does not stop the program it started, so the test stops both.
Stop-Process $pinger -ErrorAction SilentlyContinue
Get-Process share-b -ErrorAction SilentlyContinue | Stop-Process
$pinger.WaitForExit()
Wait-Process share-b -ErrorAction SilentlyContinue

Check 'the kept data file is whole and still read-only' {
    ((Get-Item $dataB).Length -eq 20000) -and (Get-Item $dataB).IsReadOnly
}

$zeros = Join-Path $root 'zeros.bin'
[IO.File]::WriteAllBytes($zeros, [byte[]]::new(20000))
$key = (Get-FileHash $zeros -Algorithm SHA256).Hash.ToLower()
Oku remove share-b
Oku gc --keep 1
Check 'gc drops the shared file once no store path holds it' { -not (Test-Path "$store\.links\$key") }
Check 'B366: gc deletes what it moved aside once the program has ended' {
    @((Join-Path $env:XDG_DATA_HOME 'oku\trash'), (Join-Path $shared 'trash')) | ForEach-Object {
        -not (Test-Path $_) -or @(Get-ChildItem $_).Count -eq 0
    } | Where-Object { -not $_ } | Measure-Object | ForEach-Object { $_.Count -eq 0 }
}

# When a shim ends, Windows ends the program it started, as stopping a program
# does on macOS and Linux.
Set-Content (Join-Path $fixtures 'linger.toml') @"
[package]
name = "linger"
[version]
value = "1.0.0"
[build]
[[build.step]]
run = "New-Item -ItemType Directory -Force '{{prefix}}/bin' | Out-Null; Copy-Item `$env:SystemRoot/System32/PING.EXE '{{prefix}}/bin/linger.exe'; Copy-Item `$env:SystemRoot/System32/cmd.exe '{{prefix}}/bin/launch.exe'"
shell = "pwsh"
"@
Oku add (Join-Path $fixtures 'linger.toml') --yes
$lingerShim = Start-Process "$bin\linger.exe" -ArgumentList '-n', '120', '127.0.0.1' -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 2
Check 'a shim and the program it started run' { @(Get-Process linger -ErrorAction SilentlyContinue).Count -eq 2 }
Stop-Process $lingerShim
Start-Sleep -Seconds 2
Check 'B367: stopping the shim stops the program it started' { -not (Get-Process linger -ErrorAction SilentlyContinue) }

# A process that the program starts keeps running, as an editor that a launcher
# opens does. launch is a copy of cmd, which starts ping and waits.
$launchShim = Start-Process "$bin\launch.exe" -ArgumentList '/c', 'ping -n 120 127.0.0.1' -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 2
Stop-Process $launchShim
Start-Sleep -Seconds 2
Check 'B367: stopping the shim leaves what its program started' {
    -not (Get-Process launch -ErrorAction SilentlyContinue) -and (Get-Process PING -ErrorAction SilentlyContinue)
}
Get-Process PING -ErrorAction SilentlyContinue | Stop-Process

# A project whose folder is gone takes its profile with it on the next gc.
$goneProject = Join-Path $root 'gone-project'
New-Item -ItemType Directory -Force $goneProject | Out-Null
Set-Content (Join-Path $goneProject 'oku.toml') ''
Push-Location $goneProject
Oku add (Join-Path $fixtures 'linger.toml') --yes
Pop-Location
$projectProfiles = { @(Get-ChildItem (Join-Path $env:XDG_DATA_HOME 'oku\profiles') -Directory -Filter 'project-*').Count }
$profilesBefore = & $projectProfiles
Remove-Item -Recurse -Force $goneProject
$gcOut = (Oku gc) -join "`n"
Check 'gc removes the profile of a project whose folder is gone' {
    ((& $projectProfiles) -eq $profilesBefore - 1) -and ($gcOut -match 'its folder is gone')
}

# Uninstall, which has to delete the running oku.exe and the junctions, while a
# program that oku installed runs from the shared store through its shim.
$null = Start-Process "$bin\linger.exe" -ArgumentList '-n', '120', '127.0.0.1' -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 2
Set-Location $env:RUNNER_TEMP
$uninstalled = (Oku self uninstall --yes --system) -join "`n"
Check 'B368: uninstall says that a program it installed still runs' { $uninstalled -match 'still runs' }
Check 'uninstall --system removes the shared root' { -not (Test-Path (Join-Path $env:ProgramData 'oku')) }
Check 'B101: oku.exe is no longer at its path' { -not (Test-Path $oku) }
Check 'data, cache and config are gone' {
    -not (Test-Path "$env:XDG_DATA_HOME\oku") -and -not (Test-Path "$env:XDG_CACHE_HOME\oku") -and
    -not (Test-Path "$env:XDG_CONFIG_HOME\oku")
}
Check 'uninstall took the shortcut, the font and its registry value away' {
    -not (Test-Path $shortcut) -and -not (Test-Path $font) -and
    -not ((Get-ItemProperty $fontsKey).PSObject.Properties.Name -contains 'oku OkuLive.ttf')
}
Check 'the project list and lock are untouched' {
    (Test-Path "$project\oku.toml") -and (Test-Path "$project\oku.lock")
}
Start-Sleep -Seconds 8
Check 'B101: the file that was moved aside is deleted once oku has exited' {
    -not (Test-Path "$oku.uninstalled")
}
Get-Process linger -ErrorAction SilentlyContinue | Stop-Process
# The deleting cmd tries every ten seconds.
for ($i = 0; $i -lt 30 -and ((Test-Path "$env:XDG_DATA_HOME\oku-uninstalled") -or (Test-Path "$env:ProgramData\oku-uninstalled")); $i++) {
    Start-Sleep -Seconds 1
}
Check 'B368: the files of the program are deleted once it has ended' {
    -not (Test-Path "$env:XDG_DATA_HOME\oku-uninstalled") -and -not (Test-Path "$env:ProgramData\oku-uninstalled")
}

# The install script, against a release that a local web server offers.
$served = Join-Path $env:RUNNER_TEMP 'oku-release'
$download = Join-Path $served 'latest\download'
New-Item -ItemType Directory -Force $download | Out-Null
Push-Location $repoRoot
go build -ldflags '-X main.version=0.0.1' -o (Join-Path $download 'oku-windows-amd64.exe') ./cmd/oku
Pop-Location
if ($LASTEXITCODE -ne 0) { throw 'go build for the install test failed' }
$digest = (Get-FileHash (Join-Path $download 'oku-windows-amd64.exe') -Algorithm SHA256).Hash.ToLower()
Set-Content (Join-Path $download 'checksums.txt') "$digest  oku-windows-amd64.exe"

$server = Start-Process python -ArgumentList '-m', 'http.server', '18767', '--directory', $served -PassThru -WindowStyle Hidden

# The server needs a moment, and how long differs from run to run.
$up = $false
foreach ($attempt in 1..30) {
    try {
        Invoke-WebRequest 'http://127.0.0.1:18767/latest/download/checksums.txt' -UseBasicParsing | Out-Null
        $up = $true
        break
    }
    catch { Start-Sleep -Seconds 1 }
}
if (-not $up) { throw 'the local release server did not start within 30 seconds' }
try {
    $env:OKU_RELEASE_URL = 'http://127.0.0.1:18767'
    $env:OKU_INSTALL_DIR = Join-Path $env:RUNNER_TEMP 'oku-installed'
    $said = (& (Join-Path $repoRoot 'install.ps1') 6>&1) -join "`n"
    $installedVersion = & (Join-Path $env:OKU_INSTALL_DIR 'oku.exe') --version
    Check 'install.ps1 puts a working oku.exe in place and prints the hook line' {
        ($installedVersion -match '0\.0\.1') -and ($said -match 'hook pwsh') -and ($said -match 'PROFILE') -and
        ($said -match 'installed oku version 0\.0\.1') -and ($said -match 'oku doctor')
    }

    # A second install finds the line in the profile every host reads, not in
    # the one $PROFILE names.
    $keptAllHosts = if (Test-Path $allHosts) { Get-Content -Raw $allHosts } else { $null }
    New-Item -Force -ItemType File $allHosts | Out-Null
    try {
        Set-Content $allHosts $hookLine
        $again = (& (Join-Path $repoRoot 'install.ps1') 6>&1) -join "`n"
        Check 'install.ps1 finds the hook line in profile.ps1 and does not ask for it again' {
            ($again -match 'already loads oku') -and ($again -notmatch 'one step left')
        }
    }
    finally {
        if ($null -eq $keptAllHosts) { Remove-Item -Force $allHosts } else { Set-Content $allHosts $keptAllHosts }
    }

    # Without Group Policy, the policy Restricted loads no profile, so the
    # profile command starts with Set-ExecutionPolicy for the user.
    $installCode = "& ([scriptblock]::Create((Get-Content -Raw '$(Join-Path $repoRoot 'install.ps1')')))"
    $restricted = (powershell -NoProfile -ExecutionPolicy Restricted -Command $installCode) -join "`n"
    Check 'B601: under Restricted without Group Policy the profile command first allows local scripts' {
        $restricted -match 'Set-ExecutionPolicy -Scope CurrentUser RemoteSigned -Force; if \(-not \(Test-Path'
    }

    # When Group Policy sets the execution policy to AllSigned, no profile loads
    # the hook. The policy also refuses install.ps1 as a file, so the installer
    # runs from a script block, as "irm | iex" runs it. PowerShell may cache
    # Group Policy in a process, so the installer runs in a new one.
    $policyKeys = 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\PowerShell', 'HKLM:\SOFTWARE\Policies\Microsoft\PowerShellCore'
    $hadKeys = $policyKeys | Where-Object { Test-Path $_ }
    $environment = Get-Item HKCU:\Environment
    $keptUserPath = $environment.GetValue('Path', $null, 'DoNotExpandEnvironmentNames')
    $keptKind = if ($null -ne $keptUserPath) { $environment.GetValueKind('Path') }
    $keptPath = $env:PATH
    try {
        foreach ($key in $policyKeys) {
            New-Item -Force $key | Out-Null
            New-ItemProperty -Force $key -Name EnableScripts -PropertyType DWord -Value 1 | Out-Null
            New-ItemProperty -Force $key -Name ExecutionPolicy -PropertyType String -Value AllSigned | Out-Null
        }
        New-ItemProperty -Force HKCU:\Environment -Name Path -PropertyType ExpandString -Value '%USERPROFILE%\oku-keep' | Out-Null

        $locked = (powershell -NoProfile -Command $installCode) -join "`n"
        $command = ($locked -split "`n" | Where-Object { $_ -match '^\s+& \{ \$dirs' } | Select-Object -First 1).Trim()
        Check 'B601: under a Group Policy execution policy install.ps1 prints the user PATH command, not the profile line' {
            ($locked -match 'Group Policy sets PowerShell''s execution policy to AllSigned') -and $command -and
            ($locked -notmatch 'one step left')
        }

        Invoke-Expression $command
        Invoke-Expression $command
        $installed = $env:OKU_INSTALL_DIR
        $userPath = (Get-Item HKCU:\Environment).GetValue('Path', $null, 'DoNotExpandEnvironmentNames')
        Check 'B601: the command puts the global bin and oku in front of the user PATH once, and keeps it REG_EXPAND_SZ' {
            ($userPath -eq "$bin;$installed;%USERPROFILE%\oku-keep") -and
            ((Get-Item HKCU:\Environment).GetValueKind('Path') -eq 'ExpandString') -and
            ((Get-Command oku.exe -CommandType Application | Select-Object -First 1).Source -eq (Join-Path $installed 'oku.exe'))
        }

        $again = (powershell -NoProfile -Command $installCode) -join "`n"
        Check 'B601: install.ps1 sees oku on the user PATH and prints no command again' {
            ($again -match 'Your user PATH has oku') -and ($again -notmatch '& \{ \$dirs')
        }

        $doctor = (& (Join-Path $installed 'oku.exe') doctor 2>&1) -join "`n"
        Check 'B602: doctor counts the global bin on PATH as set up under a Group Policy execution policy' {
            ($doctor -match 'execution policy to AllSigned') -and ($doctor -match 'run from PATH') -and
            ($doctor -notmatch 'no shell hook line found')
        }
    }
    finally {
        $env:PATH = $keptPath
        $policyKeys | Where-Object { $_ -notin $hadKeys } | ForEach-Object { Remove-Item -Recurse -Force $_ }
        if ($null -eq $keptUserPath) {
            Remove-ItemProperty HKCU:\Environment -Name Path
        }
        else {
            New-ItemProperty -Force HKCU:\Environment -Name Path -PropertyType $keptKind -Value $keptUserPath | Out-Null
        }
    }

    Add-Content (Join-Path $download 'oku-windows-amd64.exe') 'x'
    $env:OKU_INSTALL_DIR = Join-Path $env:RUNNER_TEMP 'oku-tampered'
    $refused = $false
    try { & (Join-Path $repoRoot 'install.ps1') | Out-Null } catch { $refused = $_.Exception.Message -match 'sha256' }
    Check 'install.ps1 refuses a binary that does not match checksums.txt' {
        $refused -and -not (Test-Path (Join-Path $env:OKU_INSTALL_DIR 'oku.exe'))
    }
}
finally {
    Stop-Process -Id $server.Id -Force
    Remove-Item Env:OKU_RELEASE_URL, Env:OKU_INSTALL_DIR
    Remove-Item -Recurse -Force $served, (Join-Path $env:RUNNER_TEMP 'oku-installed') -ErrorAction SilentlyContinue
}

# Hosts other than GitHub, and a URL that is the download itself. The self
# uninstall check above deleted oku.exe, so this part builds it again.
go build -C $repoRoot -o $oku ./cmd/oku
if ($LASTEXITCODE -ne 0) { throw 'go build failed' }

Oku add gitlab:gitlab-org/cli --bin glab
$glab = & "$bin\glab.exe" --version
Check 'a gitlab: project installs from a zip with its program in a directory' { $glab -match '^glab \d' }

# gitea.com at times answers the runners with a 504 or a 409. That answer is
# the server's, so the check is skipped then, and any other failure fails it.
$added = (& $oku add gitea:gitea.com/gitea/tea 2>&1) -join "`n"
if ($LASTEXITCODE -eq 0) {
    $tea = (& "$bin\tea.exe" --version) -join "`n"
    Check 'a gitea: repo installs from a single .exe' { $tea -match '\d+\.\d+' }
} elseif ($added -match 'returned (5\d\d|409) ') {
    Write-Host "skipped: a gitea: repo installs, because gitea.com failed:`n$added"
} else {
    throw "oku add gitea:gitea.com/gitea/tea exited with $LASTEXITCODE`n$added"
}

# A git-tags source on github.com. oku lists the tags through the API and runs
# no git for it (B381).
Set-Content (Join-Path $fixtures 'rgtags.toml') @'
[package]
name = "rgtags"
[version]
from = "git-tags"
repo = "https://github.com/BurntSushi/ripgrep"
[[artifact]]
match = { os = "windows", arch = "amd64" }
url = "https://github.com/BurntSushi/ripgrep/releases/download/{{version}}/ripgrep-{{version}}-x86_64-pc-windows-msvc.zip"
strip = 1
bin = ["rg.exe"]
'@
# The version is named, so the check holds when upstream tags a new one, and the
# tag list still has to hold it.
Oku add ((Join-Path $fixtures 'rgtags.toml') + '@15.2.0') --accept-unknown-age
$tagged = & "$bin\rg.exe" --version
Check 'a git-tags version installs from the tags the forge API lists' {
    $tagged -match '^ripgrep 15\.2\.0'
}

# rgtags is installed, so the download it was unpacked from is one gc keeps until
# no install has used it for two days (B387).
$rgStore = Get-ChildItem -Directory (Join-Path $env:XDG_DATA_HOME 'oku\store') |
    Where-Object Name -Like 'rgtags-*' | Select-Object -First 1
$sha = (Select-String -Path (Join-Path $rgStore.FullName 'oku-meta.toml') -Pattern "sha256 = '(.+)'"
    ).Matches[0].Groups[1].Value
$download = Join-Path $env:XDG_CACHE_HOME "oku\downloads\$sha"
Check 'the cache holds the download that rgtags was unpacked from' { Test-Path $download }

(Get-Item $download).LastWriteTime = (Get-Date).AddDays(-3)
Oku gc --cache
Check 'gc --cache deletes a download no install has used for two days' {
    -not (Test-Path $download)
}
Check 'the program still runs after its download went' {
    (& "$bin\rg.exe" --version) -match '^ripgrep 15\.2\.0'
}

Oku add https://github.com/sharkdp/hyperfine/releases/download/v1.19.0/hyperfine-v1.19.0-x86_64-pc-windows-msvc.zip
$hyperfine = & "$bin\hyperfine.exe" --version
Check 'a URL of the download installs, with its version from the file name' {
    $hyperfine -match '^hyperfine 1\.19\.0'
}

Oku add https://github.com/jqlang/jq/releases/download/jq-1.8.1/jq-windows-amd64.exe
$jq = & "$bin\jq.exe" --version
Check 'a URL of a single .exe installs as a program' { $jq -match '^jq-1\.8\.1' }

$page = (& $oku add https://gitea.com/gitea/tea 2>&1) -join "`n"
Check 'a URL of a repo page is refused and names the gitea: ref' {
    ($LASTEXITCODE -ne 0) -and ($page -match 'web page') -and ($page -match 'gitea:gitea.com/gitea/tea')
}

# A bin table: a program that runs a dep with arguments in front of the user's.
# Node stands in for any interpreter, and "-p" prints what it evaluates.
New-Item -ItemType Directory -Force $fixtures | Out-Null
Set-Content (Join-Path $fixtures 'node.toml') @'
[package]
name = "node"
[version]
value = "22.20.0"
[[artifact]]
match = { os = "windows", arch = "amd64" }
url = "https://nodejs.org/dist/v{{version}}/node-v{{version}}-win-x64.zip"
sha256_url = "https://nodejs.org/dist/v{{version}}/SHASUMS256.txt"
strip = 1
bin = ["node.exe"]
'@
Set-Content (Join-Path $fixtures 'evaluate.toml') @'
[package]
name = "evaluate"
[version]
value = "0.3.61"
[runtime]
deps = ["./node.toml"]
[[artifact]]
url = "https://registry.npmjs.org/@actions/languageserver/-/languageserver-{{version}}.tgz"
sha256 = "d152725064c64f862da5158cd630d4c67973edfb58bdabaa44054ffef03b9d03"
strip = 1
bin = [{ name = "evaluate", run = "{{dep.node.prefix}}/bin/node.exe", args = ["-p"] }]
'@

Oku add (Join-Path $fixtures 'evaluate.toml')
$evaluated = & "$bin\evaluate.exe" '6*7'
Check 'a bin table runs the dep with its arguments before the user ones' { $evaluated -eq '42' }
Check 'the dep of a bin table stays out of the profile' { -not (Test-Path "$bin\node.exe") }

# An npm package. Windows cannot run a script through PATH, so oku asks for a
# node first, and then runs the package's programs through it.
$refused = (& $oku add npm:prettier 2>&1) -join "`n"
Check 'an npm package without runtimes.node is refused and the error names the key and the example' {
    ($LASTEXITCODE -ne 0) -and ($refused -match 'runtimes\.node') -and ($refused -match 'examples/runtimes/node\.toml')
}

$configDir = Join-Path $env:XDG_CONFIG_HOME 'oku'
New-Item -ItemType Directory -Force $configDir | Out-Null
Set-Content (Join-Path $configDir 'config.toml') "[runtimes]`nnode = '$(Join-Path $fixtures 'node.toml')'"

Oku add npm:prettier
$prettier = & "$bin\prettier.exe" --version
Check 'an npm package runs through the configured node' { $prettier -match '^\d+\.\d+' }

# The store holds only a spec file for that program, so shell and run make its
# shim and delete it when they end.
$shellSays = (& $oku shell npm:prettier -- prettier --version) -join ' '
Check 'B628: shell runs a program that starts through another one' { $shellSays -eq $prettier }
$runSays = (& $oku run npm:prettier -- --version) -join ' '
Check 'B628: run starts a program that starts through another one' { $runSays -eq $prettier }
& $oku shell npm:prettier -- prettier nothing.js 2>&1 | Out-Null
Check 'B628: shell passes the exit code of that program through' { $LASTEXITCODE -eq 2 }
$shellBefore = $env:SHELL
$env:SHELL = $null
$typed = ('"typed " + (prettier --version)' | & $oku shell npm:prettier 2>&1) -join "`n"
$env:SHELL = $shellBefore
Check 'B629: a bare shell opens PowerShell when SHELL is not set' { $typed -match "typed $([regex]::Escape($prettier))" }
Check 'B628: shell and run leave no shims behind' {
    -not (Get-ChildItem ([IO.Path]::GetTempPath()) -Filter 'oku-shell-*')
}

# An npm package that lists dependencies. npm installs them with the build, and
# on Windows it runs as npm's own script beside the node.exe of the node package.
Oku add --yes npm:cowsay
$moo = (& "$bin\cowsay.exe" moo) -join "`n"
Check 'an npm package with dependencies installs and runs on Windows' { $moo -match 'moo' }

# [files]. A normal Windows user cannot create a symlink, so a linked directory
# is a junction, and a linked file or a text is a copy.
$listPath = Join-Path $configDir 'oku.toml'
$withoutFiles = Get-Content $listPath -Raw
$sources = Join-Path $configDir 'files'
New-Item -ItemType Directory -Force (Join-Path $sources 'nvim') | Out-Null
Set-Content (Join-Path $sources 'nvim\init.lua') 'first'
Set-Content (Join-Path $sources 'gitconfig') 'linked file'
# cmd reads & as the start of another command.
New-Item -ItemType Directory -Force (Join-Path $sources 'r&d') | Out-Null
Set-Content (Join-Path $sources 'r&d\notes.txt') 'research'
[IO.File]::WriteAllText((Join-Path $sources 'greeting.tmpl'), "say {{ greeting }}`r`n\{{kept}}")

$nvim = Join-Path $env:XDG_CONFIG_HOME 'nvim'
$gitconfig = Join-Path $env:XDG_CONFIG_HOME 'git\config'
$note = Join-Path $env:LOCALAPPDATA 'oku-live-files\note.txt'

Add-Content $listPath @'

[vars]
greeting = "hi"

[files]
"{{config}}/greeting.txt" = { render = "./files/greeting.tmpl" }
"{{config}}/nvim" = { link = "./files/nvim" }
"{{config}}/git/config" = { link = "./files/gitconfig" }
"{{config}}/r&d" = { link = "./files/r&d" }
"{{localappdata}}/oku-live-files/note.txt" = { text = "one", when = { os = "windows" } }
'@

Oku sync
Set-Content (Join-Path $sources 'nvim\init.lua') 'second'
Check 'a linked directory is a junction, and an edit of its source shows with no sync' {
    ((Get-Item $nvim).LinkType -eq 'Junction') -and ((Get-Content "$nvim\init.lua") -eq 'second')
}
Check 'a linked directory whose path holds & is a junction to it' {
    $rd = Join-Path $env:XDG_CONFIG_HOME 'r&d'
    ((Get-Item $rd).LinkType -eq 'Junction') -and ((Get-Content "$rd\notes.txt") -eq 'research')
}
Check 'a linked file and a text are copies with the right bytes' {
    ((Get-Content $gitconfig) -eq 'linked file') -and ((Get-Content $note -Raw) -eq 'one') -and
    (-not (Get-Item $note).LinkType)
}

Check 'a template renders to the same bytes as on the other systems' {
    [IO.File]::ReadAllText((Join-Path $env:XDG_CONFIG_HOME 'greeting.txt')) -ceq "say hi`r`n{{kept}}"
}

Set-ItemProperty $note IsReadOnly $false
Set-Content $note 'edited by hand' -NoNewline
$refused = (& $oku sync 2>&1) -join "`n"
Check 'B141: a copy that was edited by hand stops the sync, is named, and keeps the edit' {
    ($LASTEXITCODE -ne 0) -and ($refused -match 'note\.txt') -and
    ((Get-Content $note -Raw) -eq 'edited by hand')
}

Remove-Item -Force $note
Oku sync
Check 'a copy that was deleted is written again' { (Get-Content $note -Raw) -eq 'one' }

(Get-Content $listPath -Raw).Replace('text = "one"', 'text = "two"') | Set-Content $listPath -NoNewline
Oku sync
Check 'a changed text reaches the copy' { (Get-Content $note -Raw) -eq 'two' }

Oku rollback
Check 'rollback brings back the bytes of the generation before' { (Get-Content $note -Raw) -eq 'one' }

Set-Content $listPath $withoutFiles -NoNewline
Oku sync
Check 'the targets are gone once [files] is, and the source of the junction is kept' {
    (-not (Test-Path $nvim)) -and (-not (Test-Path $gitconfig)) -and (-not (Test-Path $note)) -and
    ((Get-Content (Join-Path $sources 'nvim\init.lua')) -eq 'second')
}
Remove-Item -Recurse -Force (Join-Path $env:LOCALAPPDATA 'oku-live-files') -ErrorAction SilentlyContinue

# [registry]. Two values exist before oku, so that it has something to put back.
$regKey = 'HKCU:\Software\oku-live-test'
New-Item -Force $regKey | Out-Null
Set-ItemProperty $regKey -Name Delay -Value 'before oku'
Set-ItemProperty $regKey -Name Count -Value 7 -Type DWord

Add-Content $listPath @'

[registry.'HKCU\Software\oku-live-test']
Delay = "0"
Count = 9
Enabled = true
Size = 48
Names = ["one", "two"]
Big = 5000000000
Accent = "caf\u00e9 \u65e5\u672c"
Empty = ""

[defaults."com.apple.dock"]
tilesize = 48
'@

Oku sync
$props = Get-ItemProperty $regKey
$kinds = Get-Item $regKey
Check 'B153: registry values arrive with their types, and the table of macOS is skipped' {
    ($props.Delay -eq '0') -and ($props.Count -eq 9) -and ($props.Enabled -eq 1) -and ($props.Size -eq 48) -and
    (($props.Names -join ',') -eq 'one,two') -and ($kinds.GetValueKind('Delay') -eq 'String') -and
    ($kinds.GetValueKind('Size') -eq 'DWord') -and ($kinds.GetValueKind('Names') -eq 'MultiString')
}

& $oku sync --dry-run --exit-code
Check 'B149: a sync finds no change in the values it wrote' { $LASTEXITCODE -eq 0 }

# Something other than oku changes a value, a type and an array, and deletes one.
Set-ItemProperty $regKey Delay 'other'
New-ItemProperty -Force $regKey -Name Count -PropertyType String -Value '9' | Out-Null
Set-ItemProperty $regKey Names ([string[]]('one'))
Remove-ItemProperty $regKey Size

& $oku sync --dry-run --exit-code
Check 'B651: a dry run finds the settings that changed and writes none of them' {
    ($LASTEXITCODE -eq 2) -and ((Get-ItemProperty $regKey).Delay -eq 'other')
}

Oku sync
$props = Get-ItemProperty $regKey
Check 'B149: a value that changed outside oku is written again' {
    ($props.Delay -eq '0') -and ($props.Count -eq 9) -and
    ((Get-Item $regKey).GetValueKind('Count') -eq 'DWord') -and
    (($props.Names -join ',') -eq 'one,two') -and ($props.Size -eq 48)
}

Set-Content $listPath $withoutFiles -NoNewline
Oku sync
$props = Get-ItemProperty $regKey
Check 'a value that leaves the list gets back what it held before oku, and a new one is deleted' {
    ($props.Delay -eq 'before oku') -and ($props.Count -eq 7) -and
    ((Get-Item $regKey).GetValueKind('Count') -eq 'DWord') -and
    ($null -eq $props.Enabled) -and ($null -eq $props.Size) -and ($null -eq $props.Names)
}
Remove-Item -Recurse -Force $regKey

# Secrets. oku installs age, which then makes a throwaway key and an encrypted
# file. oku decrypts an age file itself, so the sync needs neither program.
Set-Content (Join-Path $fixtures 'age.toml') @'
[package]
name = "age"
[version]
value = "1.3.2"
[[artifact]]
match = { os = "windows", arch = "amd64" }
url = "https://github.com/FiloSottile/age/releases/download/v{{version}}/age-v{{version}}-windows-amd64.zip"
strip = 1
bin = ["age.exe", "age-keygen.exe"]
'@
Oku add (Join-Path $fixtures 'age.toml')

$keys = Join-Path $env:XDG_CONFIG_HOME 'sops\age\keys.txt'
New-Item -ItemType Directory -Force (Split-Path $keys) | Out-Null
& "$bin\age-keygen.exe" -o $keys 2>$null
$recipient = & "$bin\age-keygen.exe" -y $keys

$plain = Join-Path $root 'plain.txt'
[IO.File]::WriteAllText($plain, 'windows-secret')
& "$bin\age.exe" -r $recipient -o (Join-Path $sources 'key.age') $plain
if ($LASTEXITCODE -ne 0) { throw 'age could not encrypt' }
Remove-Item $plain

$withoutSecret = Get-Content $listPath -Raw
Add-Content $listPath "`n[files]`n`"{{config}}/secret-key`" = { secret = `"./files/key.age`" }`n"
Oku sync

$secretTarget = Join-Path $env:XDG_CONFIG_HOME 'secret-key'
$secretStore = Join-Path $env:XDG_DATA_HOME 'oku\secrets'
Check 'oku decrypts an age secret itself' {
    [IO.File]::ReadAllText($secretTarget) -ceq 'windows-secret'
}

function OnlyTheUser($path) {
    $acl = Get-Acl $path
    $me = [Security.Principal.WindowsIdentity]::GetCurrent().User
    $who = @($acl.Access | ForEach-Object { $_.IdentityReference.Translate([Security.Principal.SecurityIdentifier]) })
    $acl.AreAccessRulesProtected -and ($who.Count -eq 1) -and ($who[0] -eq $me)
}
Check 'only the current user may read the secret, its copy and their directory' {
    (OnlyTheUser $secretTarget) -and (OnlyTheUser $secretStore) -and
    (OnlyTheUser (Get-ChildItem $secretStore)[0].FullName)
}

Set-Content $listPath $withoutSecret -NoNewline
Oku sync
Check 'a secret that leaves the list is deleted with its copy' {
    (-not (Test-Path $secretTarget)) -and (@(Get-ChildItem $secretStore).Count -eq 0)
}

# A Go program from the module proxy, built with the go that config.toml names
# in [runtimes]. The vendor step and go install run through pwsh.
$goToml = Join-Path $fixtures 'go.toml'
Set-Content $goToml @'
[package]
name = "go"
[version]
value = "1.26.4"
[[artifact]]
url = "https://dl.google.com/go/go{{version}}.{{os}}-{{arch}}.zip"
sha256_url = "https://dl.google.com/go/go{{version}}.{{os}}-{{arch}}.zip.sha256"
strip = 1
bin = ["bin/go.exe", "bin/gofmt.exe"]
'@
Add-Content (Join-Path $configDir 'config.toml') "`ngo = '$($goToml -replace '\\', '/')'"
Oku add --yes go:mvdan.cc/gofumpt
$gofumpt = & "$bin\gofumpt.exe" --version
Check 'a go: ref builds on Windows and the program knows its version' { $gofumpt -match '^v\d' }
$gofumptSpec = (Get-Content "$bin\gofumpt.shim") -join "`n"
Check 'the go that built a go: program stays off its PATH' { $gofumptSpec -notmatch '\\go-1\.26\.4-' }

# A crate from crates.io, built with the cargo on PATH, which the runner has from
# rustup. The vendor step and cargo install run through pwsh.
Oku add --yes cargo:hexyl
$hexyl = & "$bin\hexyl.exe" --version
Check 'a cargo: ref builds on Windows' { $hexyl -match '^hexyl \d' }

# Python packages from PyPI with uv, through a python that the list names. oku
# refuses a pypi: ref without one. ruff ships a binary, and httpie console
# scripts, which become shims.
$pythonToml = Join-Path $fixtures 'python.toml'
Set-Content $pythonToml @'
[package]
name = "python"
[version]
value = "3.13.15"
[[artifact]]
url = "https://github.com/astral-sh/python-build-standalone/releases/download/20260901/cpython-3.13.15+20260901-x86_64-pc-windows-msvc-install_only.tar.gz"
strip = 1
bin = ["python.exe"]
'@
$refused = (& $oku add pypi:ruff 2>&1) -join "`n"
Check 'a pypi package without runtimes.python is refused and the error names the key and the example' {
    ($LASTEXITCODE -ne 0) -and ($refused -match 'runtimes\.python') -and ($refused -match 'examples/runtimes/python\.toml')
}
Add-Content $listPath "`n[runtimes]`npython = '$($pythonToml -replace '\\', '/')'`n"
Oku add --yes pypi:ruff pypi:httpie
$ruff = & "$bin\ruff.exe" --version
Check 'a pypi: package that ships a binary installs on Windows' { $ruff -match '^ruff \d' }
$http = & "$bin\http.exe" --version
Check 'a console script of a pypi: package runs on Windows through its shim' { $http -match '^\d' }
$httpSpec = (Get-Content "$bin\http.shim") -join "`n"
Check 'a pypi: program finds its python on PATH, and not the uv that installed it' {
    ($httpSpec -match 'dir = .*\\python-3\.13\.15-') -and ($httpSpec -notmatch '\\uv-')
}

# python.exe loads python313.dll from beside the real file in its download. With
# the download's own directory kept, that file sits in pkg\python, the shape of
# most Windows archives. A user who may not create symlinks gets a copy in the
# store's bin, with no DLL beside it, so the shim names the real file instead.
$nestedToml = Join-Path $fixtures 'python-nested.toml'
Set-Content $nestedToml @'
[package]
name = "python-nested"
[version]
value = "3.13.15"
[[artifact]]
url = "https://github.com/astral-sh/python-build-standalone/releases/download/20260901/cpython-3.13.15+20260901-x86_64-pc-windows-msvc-install_only.tar.gz"
bin = ["python/python.exe"]
'@
Oku add $nestedToml
$nestedSpec = (Get-Content "$bin\python.shim") -join "`n"
Check 'the shim of a program in a directory of its download names the real file' {
    $nestedSpec -match 'path = .*\\pkg\\python\\python\.exe'
}
$version = & "$bin\python.exe" --version
Check 'B81: a program that loads a DLL beside it in a directory of its download runs from its shim' {
    $version -match '^Python 3\.13'
}

# A package that an older oku unpacked has no spec beside the link in its bin.
# The next install writes it, with no new download.
$nestedTarget = [regex]::Match($nestedSpec, 'path = (.+)').Groups[1].Value
$nestedStore = Split-Path (Split-Path (Split-Path $nestedTarget))
Oku remove python-nested
Remove-Item "$nestedStore\bin\python.shim"
Oku add $nestedToml
Check 'an install writes the spec that an older oku left out of the store' {
    (Test-Path "$nestedStore\bin\python.shim") -and
    ((& "$bin\python.exe" --version) -match '^Python 3\.13')
}
Oku remove python-nested

# The same program with the download's directory stripped. The real file and its
# DLL then sit at the top of pkg.
Oku add $pythonToml
$version = & "$bin\python.exe" --version
Check 'B81: a program that loads a DLL beside it in its download runs from its shim' { $version -match '^Python 3\.13' }

# A build step runs python from a build dep, and python loads the DLL beside it
# in the dep's download.
$byPython = Join-Path $fixtures 'by-python.toml'
Set-Content $byPython @"
[package]
name = "by-python"
[version]
value = "1.0.0"
[build]
deps = [{ ref = "$($pythonToml -replace '\\', '/')" }]
[[build.step]]
run = '''python -c "open('made.txt', 'w').write('made by python')"'''
shell = "pwsh"
[[build.step]]
install = { share = ["made.txt"] }
"@
Oku add $byPython --yes
# The store is in the data directory or, after setup --system, the shared root.
$made = Get-ChildItem -Recurse -Filter made.txt -ErrorAction SilentlyContinue `
    (Join-Path $env:XDG_DATA_HOME 'oku'), (Join-Path $env:ProgramData 'oku') |
    Select-Object -First 1 | Get-Content
Check 'B81: a build step runs a program of a dep that loads a DLL beside it' { $made -eq 'made by python' }
Oku remove by-python

# A build step runs a program of a dep that reads a file beside the path it
# started from, as the gcc.exe of llvm-mingw runs the clang beside it. Only the
# program is in the dep's bin, and the file is beside it in the download.
$besideSrc = Join-Path $fixtures 'beside-src'
$besideKit = Join-Path $fixtures 'beside-kit'
New-Item -ItemType Directory -Force $besideSrc, (Join-Path $besideKit 'kit') | Out-Null
Set-Content (Join-Path $besideSrc 'go.mod') 'module beside'
Set-Content (Join-Path $besideSrc 'main.go') @'
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	self, _ := os.Executable()
	text, err := os.ReadFile(filepath.Join(filepath.Dir(self), "beside.txt"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(string(text))
}
'@
go build -C $besideSrc -o (Join-Path $besideKit 'kit\beside.exe') .
Set-Content (Join-Path $besideKit 'kit\beside.txt') 'read beside the program'
$besideZip = Join-Path $fixtures 'beside-kit.zip'
Compress-Archive -Force -Path (Join-Path $besideKit '*') -DestinationPath $besideZip
Set-Content (Join-Path $fixtures 'beside-kit.toml') @"
[package]
name = "beside-kit"
[version]
value = "1.0.0"
[[artifact]]
url = "file:///$($besideZip -replace '\\', '/')"
bin = ["kit/beside.exe"]
"@
$byBeside = Join-Path $fixtures 'by-beside.toml'
Set-Content $byBeside @"
[package]
name = "by-beside"
[version]
value = "1.0.0"
[build]
deps = [{ ref = "$((Join-Path $fixtures 'beside-kit.toml') -replace '\\', '/')" }]
[[build.step]]
run = "beside > read.txt"
shell = "cmd"
[[build.step]]
install = { share = ["read.txt"] }
"@
Oku add $byBeside --yes
$read = Get-ChildItem -Recurse -Filter read.txt -ErrorAction SilentlyContinue `
    (Join-Path $env:XDG_DATA_HOME 'oku'), (Join-Path $env:ProgramData 'oku') |
    Select-Object -First 1 | Get-Content
Check 'B599: a build step runs a program of a dep that reads a file beside it' { $read -eq 'read beside the program' }
Oku remove by-beside

# A vendor step of each kind, with no sh among the build's tools, although the
# runner has Git's sh on PATH (B598). Each build then uses what it vendored.
$vgo = Join-Path $fixtures 'vgo'
$vgreet = Join-Path $fixtures 'vgreet'
New-Item -ItemType Directory -Force $vgo | Out-Null
New-Item -ItemType Directory -Force $vgreet | Out-Null
Set-Content (Join-Path $vgreet 'go.mod') "module example.com/greet`n`ngo 1.21"
Set-Content (Join-Path $vgreet 'greet.go') "package greet`n`nfunc Text() string { return `"vendored by go`" }"
Set-Content (Join-Path $vgo 'go.mod') "module vgo`n`ngo 1.21`n`nrequire example.com/greet v0.0.0`n`nreplace example.com/greet => $($vgreet -replace '\\', '/')"
Set-Content (Join-Path $vgo 'main.go') "package main`n`nimport (`n`t`"os`"`n`n`t`"example.com/greet`"`n)`n`nfunc main() { os.WriteFile(`"made.txt`", []byte(greet.Text()), 0o644) }"

$vnpm = Join-Path $fixtures 'vnpm'
New-Item -ItemType Directory -Force $vnpm | Out-Null
Set-Content (Join-Path $vnpm 'package.json') '{ "name": "vnpm", "version": "1.0.0", "dependencies": { "ms": "2.1.3" } }'
Push-Location $vnpm
npm install --package-lock-only --ignore-scripts --no-audit --no-fund | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'npm could not write the lockfile' }
Pop-Location

$vpip = Join-Path $fixtures 'vpip'
New-Item -ItemType Directory -Force $vpip | Out-Null
Set-Content (Join-Path $vpip 'requirements.txt') 'six==1.16.0'

$vendorBuild = @'
[package]
name = "vendor-{0}"
[version]
value = "1.0.0"
[build]
{1}
[[build.step]]
run = "Copy-Item '{2}/*' ."
shell = "pwsh"
[[build.step]]
vendor = "{0}"
[[build.step]]
run = '''{3}'''
shell = "pwsh"
{4}
[[build.step]]
install = {{ share = ["made.txt"] }}
'@
$vendorCases = @(
    @('go', 'needs = ["go"]', $vgo, 'go build -mod=vendor -o vgo.exe .; ./vgo.exe', 'env = { GOTOOLCHAIN = "local", GOFLAGS = "-buildvcs=false" }', 'vendored by go'),
    @('npm', "deps = [{ ref = `"$((Join-Path $fixtures 'node.toml') -replace '\\', '/')`" }]", $vnpm,
        "node -e `"require('fs').writeFileSync('made.txt', require('ms')(60000))`"", '', '1m'),
    @('pip', "deps = [{ ref = `"$($pythonToml -replace '\\', '/')`" }]", $vpip,
        "python -m pip install -q --no-index --find-links vendor/pip --target lib six; python -c `"import sys; sys.path.insert(0, 'lib'); import six; open('made.txt', 'w').write(six.__version__)`"",
        '', '1.16.0')
)
foreach ($case in $vendorCases) {
    $kind = $case[0]
    $manifest = Join-Path $fixtures "vendor-$kind.toml"
    Set-Content $manifest ($vendorBuild -f $kind, $case[1], ($case[2] -replace '\\', '/'), $case[3], $case[4])
    Oku add $manifest --yes
    $made = Get-ChildItem -Recurse -Filter made.txt -ErrorAction SilentlyContinue `
        (Join-Path $env:XDG_DATA_HOME 'oku'), (Join-Path $env:ProgramData 'oku') |
        Where-Object { $_.FullName -match "\\vendor-$kind-" } | Select-Object -First 1 | Get-Content
    Check "B598: a vendor = `"$kind`" build runs on Windows without sh" { $made -eq $case[5] }
    Oku remove "vendor-$kind"
}

# A program whose dep ships a DLL gets a link to that DLL beside it. Windows
# looks in the program's directory first, and in the working directory before
# PATH, so a DLL of the same name where the user runs it does not load instead.
$dllKit = Join-Path $fixtures 'dllkit'
New-Item -ItemType Directory -Force $dllKit | Out-Null
Set-Content (Join-Path $dllKit 'okudep.dll') 'a DLL of the dep'
$dllZip = Join-Path $fixtures 'dllkit.zip'
Compress-Archive -Force -Path (Join-Path $dllKit '*') -DestinationPath $dllZip
# A manifest on this machine may download from a file:// URL with a drive.
Set-Content (Join-Path $fixtures 'dllkit.toml') @"
[package]
name = "dllkit"
[version]
value = "1.0.0"
[[artifact]]
url = "file:///$($dllZip -replace '\\', '/')"
share = ["okudep.dll"]
"@
$dllKitRef = (Join-Path $fixtures 'dllkit.toml') -replace '\\', '/'
Set-Content (Join-Path $fixtures 'dlluser.toml') @"
[package]
name = "dlluser"
[version]
value = "1.0.0"
[runtime]
deps = [{ ref = "$dllKitRef" }]
[build]
needs = ["go"]
[[build.step]]
run = "Copy-Item '$mainGo' main.go; Set-Content go.mod 'module dlluser'; go build -o dlluser.exe ."
shell = "pwsh"
[[build.step]]
install = { bin = ["dlluser.exe"] }
"@
Oku add (Join-Path $fixtures 'dlluser.toml') --yes
$dllUser = [regex]::Match(((Get-Content "$bin\dlluser.shim") -join "`n"), 'path = (.+)').Groups[1].Value.Trim()
Check 'B430: the DLL of a dep sits beside the program that loads it' {
    Test-Path (Join-Path (Split-Path $dllUser) 'okudep.dll')
}

# A download gets the same links. When the dep moves to a new version, the
# package's store path changes with it, so the link holds the new DLL.
$dllArt = Join-Path $fixtures 'dllart'
New-Item -ItemType Directory -Force $dllArt | Out-Null
Copy-Item $dllUser (Join-Path $dllArt 'dllart.exe')
$dllArtZip = Join-Path $fixtures 'dllart.zip'
Compress-Archive -Force -Path (Join-Path $dllArt '*') -DestinationPath $dllArtZip
Set-Content (Join-Path $fixtures 'dllart.toml') @"
[package]
name = "dllart"
[version]
value = "1.0.0"
[runtime]
deps = [{ ref = "$dllKitRef" }]
[[artifact]]
url = "file:///$($dllArtZip -replace '\\', '/')"
bin = ["dllart.exe"]
"@
Oku remove dlluser
Oku add (Join-Path $fixtures 'dllart.toml') --yes
$artDll = { Get-Content -Raw (Join-Path (Split-Path ([regex]::Match(((Get-Content "$bin\dllart.shim") -join "`n"), 'path = (.+)').Groups[1].Value.Trim())) 'okudep.dll') }
Check 'B430: a download gets the DLL of its dep beside its program' { (& $artDll).Trim() -eq 'a DLL of the dep' }
Set-Content (Join-Path $dllKit 'okudep.dll') 'the next DLL of the dep'
$dllZip2 = Join-Path $fixtures 'dllkit2.zip'
Compress-Archive -Force -Path (Join-Path $dllKit '*') -DestinationPath $dllZip2
(Get-Content -Raw (Join-Path $fixtures 'dllkit.toml')).Replace('1.0.0', '2.0.0').Replace('dllkit.zip', 'dllkit2.zip') |
    Set-Content (Join-Path $fixtures 'dllkit.toml')
Oku update --yes
Check 'B430: a new version of the dep replaces the DLL beside the program' { (& $artDll).Trim() -eq 'the next DLL of the dep' }
Oku remove dllart

# The profile makes the shim that runs a bin table with run, so the store holds
# only its spec. oku gives completions.generate a shim of its own, so the
# command can run it.
$wrapGen = Join-Path $fixtures 'wrapgen'
New-Item -ItemType Directory -Force $wrapGen | Out-Null
Set-Content -Encoding ascii (Join-Path $wrapGen 'tool.cmd') '@echo complete %2'
$wrapGenZip = Join-Path $fixtures 'wrapgen.zip'
Compress-Archive -Force -Path (Join-Path $wrapGen '*') -DestinationPath $wrapGenZip
Set-Content (Join-Path $fixtures 'wrapgen.toml') @"
[package]
name = "wrapgen"
[version]
value = "1.0.0"
[[artifact]]
url = "file:///$($wrapGenZip -replace '\\', '/')"
bin = [{ name = "wrapgen", run = "cmd", args = ["/C", "{{pkg}}/tool.cmd"] }]
completions = { generate = "wrapgen completions {{shell}}" }
"@
Oku add (Join-Path $fixtures 'wrapgen.toml') --yes
$wrapGenFish = Join-Path $env:XDG_DATA_HOME 'oku\profiles\global\current\share\completions\fish\wrapgen.fish'
Check 'B214: completions.generate runs a bin table with run on Windows' {
    (Get-Content -Raw $wrapGenFish) -match 'complete fish'
}
# An arg that names no directory of the package keeps its slash, so cmd gets /C.
$wrapGenRan = & "$bin\wrapgen.exe" completions zsh
Check 'B553: a bin table passes an arg such as /C as written' { $wrapGenRan -match 'complete zsh' }
Oku remove wrapgen

# The hook runs a package's completion file on the first Tab, in PowerShell 7
# and in Windows PowerShell. The store holds plaintab as a .exe and a .shim.
# wraptab starts through cmd, and the store holds only its .shim.
$tab = Join-Path $fixtures 'tab'
New-Item -ItemType Directory -Force $tab | Out-Null
Copy-Item "$env:WINDIR\System32\whoami.exe" (Join-Path $tab 'plaintab.exe')
Set-Content -Encoding ascii (Join-Path $tab 'tool.cmd') '@echo hi'
Set-Content -Encoding ascii (Join-Path $tab '_tab.ps1') @'
$global:tabRan = $true
Register-ArgumentCompleter -Native -CommandName plaintab, wraptab -ScriptBlock { 'from-the-file' }
'@
New-Item -ItemType Directory -Force (Join-Path $tab 'tab-notes') | Out-Null
Set-Content -Encoding ascii (Join-Path $tab 'tab-notes\a.txt') 'a note'
$tabZip = Join-Path $fixtures 'tab.zip'
Compress-Archive -Force -Path (Join-Path $tab '*') -DestinationPath $tabZip
Set-Content (Join-Path $fixtures 'tab.toml') @"
[package]
name = "tab"
[version]
value = "1.0.0"
[[artifact]]
url = "file:///$($tabZip -replace '\\', '/')"
bin = ["plaintab.exe", { name = "wraptab", run = "cmd", args = ["/C", "{{pkg}}/tool.cmd"] }]
completions = { pwsh = "_tab.ps1" }
share = ["tab-notes"]
"@
Oku add (Join-Path $fixtures 'tab.toml') --yes
# This runner may create symlinks, so the store holds them for these.
$tabShare = Join-Path $env:XDG_DATA_HOME 'oku\profiles\global\current\share'
Check 'B630: a file and a folder that the store holds as symlinks open in the profile' {
    ((Get-Content -Raw "$tabShare\completions\pwsh\_tab.ps1") -match 'from-the-file') -and
    ((Get-Content "$tabShare\tab-notes\a.txt") -eq 'a note')
}
$tabScript = Join-Path $fixtures 'tab.ps1'
Set-Content -Encoding ascii $tabScript @"
Invoke-Expression ((& '$oku' hook pwsh) -join [Environment]::NewLine)
"before: `$(`$null -ne `$global:tabRan)"
foreach (`$typed in 'plaintab x', 'plaintab.exe x', 'wraptab x', 'wraptab x') {
    "`$typed => `$((TabExpansion2 `$typed `$typed.Length).CompletionMatches.CompletionText -join ' ')"
}
"@
foreach ($shell in 'pwsh', 'powershell') {
    $tabbed = (& $shell -NoProfile -ExecutionPolicy Bypass -File $tabScript 2>&1) -join "`n"
    Write-Host $tabbed
    Check "B627: $shell runs no completion file before the first Tab" { $tabbed -match 'before: False' }
    Check "B627: $shell completes a program that is a .exe" {
        ($tabbed -match 'plaintab x => from-the-file') -and ($tabbed -match 'plaintab\.exe x => from-the-file')
    }
    Check "B627: $shell completes a program that starts through another one, twice" {
        [regex]::Matches($tabbed, 'wraptab x => from-the-file').Count -eq 2
    }
}
$hook = (& $oku hook pwsh) -join "`n"
Check 'B627: the hook names no .shim file' { ($hook -match "_oku_register 'wraptab'") -and ($hook -notmatch "_oku_register '[^']*\.shim'") }
Oku remove tab
Check 'B630: remove takes the folder away' { -not (Test-Path "$tabShare\tab-notes") }

# A machine without PowerShell 7 builds registry packages with the Windows
# PowerShell 5.1 that Windows ships. The runner has PowerShell 7, so its
# directory leaves PATH for these two builds.
$pathBefore = $env:PATH
$env:PATH = (($env:PATH -split ';') | Where-Object { $_ -and -not (Test-Path (Join-Path $_ 'pwsh.exe')) }) -join ';'
try {
    Check 'pwsh is off PATH for this case' { -not (Get-Command pwsh -ErrorAction SilentlyContinue) }
    Oku add --yes go:mvdan.cc/sh/v3/cmd/shfmt pypi:cowsay
} finally {
    $env:PATH = $pathBefore
}
$shfmt = & "$bin\shfmt.exe" --version
Check 'B269: a go: ref builds with Windows PowerShell when PowerShell 7 is missing' { $shfmt -match '\d+\.\d+' }
$moo = (& "$bin\cowsay.exe" -t moo) -join "`n"
Check 'B269: a pypi: ref builds with Windows PowerShell when PowerShell 7 is missing' { $moo -match 'moo' }

# In this project the go package is also the runtime of a go: package, so one
# sync downloads the go zip twice at once. Windows refuses to replace the file
# while the other install unpacks it.
$goProject = Join-Path $root 'go-project'
New-Item -ItemType Directory -Force $goProject | Out-Null
Set-Content (Join-Path $goProject 'go.toml') @'
[package]
name = "go"
[version]
value = "1.26.4"
[[artifact]]
url = "https://dl.google.com/go/go{{version}}.{{os}}-{{arch}}.zip"
sha256_url = "https://dl.google.com/go/go{{version}}.{{os}}-{{arch}}.zip.sha256"
strip = 1
bin = ["bin/go.exe", "bin/gofmt.exe"]
'@
Set-Content (Join-Path $goProject 'oku.toml') @'
[runtimes]
go = "./go.toml"
[packages]
go = "./go.toml"
stringer = "go:golang.org/x/tools/cmd/stringer"
'@
Set-Location $goProject
Oku sync --yes
Set-Location $root
Check 'packages that share a download install in one sync' {
    Test-Path (Join-Path $env:XDG_DATA_HOME 'oku\profiles\project-*\current\bin\stringer.exe')
}

# oku never runs as a shim under its own name, so a spec planted beside it
# runs nothing.
$planted = Join-Path $root 'planted'
New-Item -ItemType Directory -Force $planted | Out-Null
Copy-Item $oku (Join-Path $planted 'oku.exe')
Set-Content -Encoding ascii (Join-Path $planted 'oku.shim') "path = $env:WINDIR\System32\whoami.exe"
$plantedVersion = & (Join-Path $planted 'oku.exe') --version
Check 'a shim file beside oku runs nothing' { ($plantedVersion -join ' ') -match '^oku version' }

# A process that a build started may still hold a directory for a moment.
Set-Location $repoRoot
foreach ($try in 1..30) {
    try { Remove-Item -Recurse -Force $root; break } catch {
        if ($try -eq 30) { Get-Process go* -ErrorAction SilentlyContinue | Format-Table Id, Path; throw }
        Start-Sleep 1
    }
}
Write-Host 'live test passed'
