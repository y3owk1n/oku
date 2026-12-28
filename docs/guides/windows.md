# Use oku on Windows

You end up with oku working on Windows the way it does on macOS and Linux,
without administrator rights and without developer mode. This page covers only
what differs. Everything else in these docs applies as written.

## Install oku

In PowerShell:

```powershell
irm https://raw.githubusercontent.com/y3owk1n/oku/main/install.ps1 | iex
```

The script puts `oku.exe` in `%LOCALAPPDATA%\oku\bin` after it checks the
sha256 against the release's `checksums.txt`, and the minisign signature when
`minisign` is on `PATH`. It edits no file of yours.

## Set up PowerShell

The script ends by printing one line for the file that `$PROFILE` names, and a
command that appends it. The line is:

```powershell
if (Test-Path "$HOME\AppData\Local\oku\bin\oku.exe") { Invoke-Expression ((& "$HOME\AppData\Local\oku\bin\oku.exe" hook pwsh) -join [Environment]::NewLine) }
```

It puts `oku.exe` and the programs oku installs on `PATH`, loads the
completions of `oku` and of the programs you install, and applies a [project's](projects.md) programs while you
are inside it. It wraps your `prompt` function and keeps `$LASTEXITCODE`. oku
never edits your profile itself.

`$PROFILE` names the profile of the current host, such as
`Documents\WindowsPowerShell\Microsoft.PowerShell_profile.ps1`. The line also
works in `profile.ps1` beside it, which every host reads, and in the
`PowerShell` directory that PowerShell 7 uses. `oku doctor` reads all of them,
and follows `Documents` to OneDrive when Windows keeps it there.

PowerShell also loads the completions that installed packages ship, from the
profile's `share\completions\pwsh`. It runs a package's file when you press Tab
after a program of that package.

## Know why a profile looks different

A normal Windows user may not create symlinks, so oku builds a
[profile](../how-oku-works.md#profile) from what every user may create:

- `current` is a directory junction, not a symlink.
- Each program in `bin` is a [shim](../how-oku-works.md#shim), such as
  `bin\rg.exe` beside `bin\rg.shim`. The shim is a copy of `oku.exe` that
  starts the real program in the store, passes the arguments, stdin and stdout
  through, and exits with the program's exit code. Stopping the shim, as an
  editor does with a language server it started, stops the program too. A
  process that the program starts keeps running, as on macOS and Linux.
- Other files are hard links into the store, or copies across volumes.

A shim starts the program's real file in the download, wherever that file sits
in it, so Windows finds the DLLs the package ships beside it. The shim also puts
the `bin` directories of the package's runtime deps, and the downloads of the
package and those deps, at the front of `PATH`. That is how the program finds
the DLLs of its deps from any directory.

Windows looks for a DLL in the program's directory, then in the working
directory, and only then on `PATH`. So oku also puts a hard link to each DLL of
a runtime dep beside the package's programs in the store, unless the package
ships a file of that name. A DLL of the same name in the folder you run the
program from then does not load instead of the dep's. The links stay in the
store and do not appear in your profile's `bin`. When a dep moves to another
version, the package gets a new store path with links to the new DLLs.

Shims are hard links to one copy of oku in `%LOCALAPPDATA%\oku\shims\`, so they
take no extra space. After you replace `oku.exe`, new shims use a new copy, and
old generations keep the old one until `oku gc --keep N` removes them. The old
copy in `shims\` stays.

Windows refuses to delete a program that runs, and every link to it. When
`oku gc` or `oku self uninstall` has to delete such a file, it moves the file
aside on the same volume, finishes, and deletes the file once the program has
ended.

Switching generations takes two renames on Windows, one on macOS and Linux.
When oku is killed between them, the next command puts the previous generation
back.

## Place apps and fonts

| | Where |
|---|---|
| `app = [...]` | `%APPDATA%\Microsoft\Windows\Start Menu\Programs\oku-<name>.lnk`, a shortcut to the program in the store |
| `font = [...]` | `%LOCALAPPDATA%\Microsoft\Windows\Fonts\<file>`, and a value `oku <file>` under `HKCU\Software\Microsoft\Windows NT\CurrentVersion\Fonts` |

Windows shows a per-user font to programs only when the registry names it, so
oku writes that value and deletes it again with the font. oku creates the
shortcut through `powershell`. `oku remove`, `oku rollback` and
`oku self uninstall` take all of it away, as on the other systems.

A Windows artifact names its program in `app`, as `app = ["bin/foo.exe"]`. See
[Apps and fonts](../reference/manifest.md#apps-and-fonts).

## Place files in your home directory

[`[files]`](dotfiles.md) uses what Windows allows:

| Entry | On Windows |
|---|---|
| `link` to a directory | A junction. An edit of the source shows at once. |
| `link` to a file | A copy. Run `oku sync` after you edit the source. |
| `text`, `render` | A copy of the content in the generation. `oku rollback` writes the bytes of that generation. |
| `secret` | A copy, with an access control list that names you alone and inherits nothing. |

oku records the sha256 of each copy. When you edit a copy by hand, the next
`sync`, `add`, `remove`, `update` or `rollback` stops before it changes
anything and names the file. Move the change into the source or into
`oku.toml`, delete the copy, and run the command again. oku writes a deleted
copy again.

`mode` does not apply on Windows.

| Location | On Windows |
|---|---|
| `{{config}}` | `%APPDATA%`, unless `XDG_CONFIG_HOME` is set |
| `{{data}}` | `%LOCALAPPDATA%`, unless `XDG_DATA_HOME` is set |
| `{{appdata}}`, `{{localappdata}}` | Windows only. An entry that uses one needs `when = { os = "windows" }`. |

Your age key for [secrets](secrets.md) goes in `%APPDATA%\sops\age\keys.txt`.

## Change registry settings

[`[registry]`](os-settings.md) sets values under `HKCU` through `reg.exe`. oku
puts back the value a name had before, with its type, when the name leaves the
list, on `oku rollback` and on `oku self uninstall`. When another program
changes a value, the next `oku sync` writes the one of your list again. Some
programs read a value only when they start, so restart them to see a change.

## Run a service

A [service](services.md) is a scheduled task named `oku-<name>`. It runs as
you, with your normal rights, and only while you are logged on.

| | |
|---|---|
| Turned on | The task has a trigger for your logon, and oku starts it right away. |
| Installed, not turned on | The task has no trigger. `oku service start <name>` runs it. |
| A job, with a `schedule` | The task has a trigger that repeats every so many minutes, or one at the time and weekdays it names. A run that the machine missed starts once it is on. oku does not start a job when it installs it, and `restart` does not apply. |
| Priority | Below normal, the Task Scheduler default. Normal for a service with [`interactive = true`](../reference/manifest.md#service). |
| Definition | `%LOCALAPPDATA%\oku\services\<name>.json` |
| Output | `%LOCALAPPDATA%\oku\logs\<name>.log` |

The program runs without a window. Stopping the task ends the program too.

Task Scheduler restarts a task only after it fails. So `restart = "always"`
behaves like `restart = "on-failure"`. One minute after a failure the task
starts again. A program that exits with code 0 stays stopped.

When a service exits right after `oku service start`, the error names its log,
as in `<name> started and then exited, look at %LOCALAPPDATA%\oku\logs\<name>.log`.

## Install for every user

[System scope](system-wide.md) works as on the other systems: `system = true`
in the list, `--system` on the command, and oku lists every file and asks
before it writes.

| | Where |
|---|---|
| Apps | `%ProgramData%\Microsoft\Windows\Start Menu\Programs\oku-<name>.lnk` |
| Fonts | `%SystemRoot%\Fonts\<file>`, and a value `oku <file>` under `HKLM\Software\Microsoft\Windows NT\CurrentVersion\Fonts` |
| Services | A scheduled task `oku-<name>` that runs as you from boot, through an S4U logon that needs no password. With `run_as = "root"` it runs as the `SYSTEM` account. A job runs on its schedule instead. |
| Service definitions and output | `%ProgramData%\oku\services\`, and the output in your data directory, or in `%ProgramData%\oku\logs\` for a `SYSTEM` task |
| Shared store root | `%ProgramData%\oku`, from `oku setup --system`. It takes no permission from `%ProgramData%`, Administrators own it, and only `SYSTEM`, Administrators and your user can write in it. |

oku refuses `%ProgramData%\oku` when another user made it first, since any
user can make a folder there. Delete it, then run the command again.

Windows has no `sudo`. In a terminal that runs as administrator, oku does the
privileged step directly. In a normal terminal it asks through the Windows
consent prompt, once per file.

A system service is a scheduled task, not a Windows service. A program has to
implement the Windows service control protocol to be a Windows service, and a
package's program does not. The task runs from boot with no user logged on.

## Build from source

Windows has no sandbox that oku can use, so a build from source can reach the
network and read your files. oku says so in the approval prompt and after every
build, and `require_sandbox = true` in `config.toml` refuses such builds. See
[The build sandbox](../reference/sandbox.md#without-a-sandbox). The
build still gets a scrubbed environment with a scratch home and temp
directory, see [the build environment](../reference/manifest.md#the-build-environment).

A manifest's `run` step that can run on Windows must name its shell, `pwsh` or
`cmd`. `oku manifest lint` fails on one that sets no shell, or sets `sh` or
`bash`. Give a step for `sh` a `when` that leaves Windows out, and a step for
Windows its own `when = { os = "windows" }`. `pwsh` is PowerShell 7 when it is
installed, else the Windows PowerShell 5.1 that ships with Windows. oku's own
steps for `npm:`, `pypi:`, `go:` and `cargo:` refs need no PowerShell 7. oku
looks for the shell on the build's `PATH` and not on yours, so the `sh` of Git
for Windows does not run a step.

A step runs a build dep's program from its real file in the dep's download, as
a shim does, and not from the link in the dep's `bin`. oku puts the folder of
each such file ahead of the dep's `bin` on the build's `PATH`. A program that
runs the files beside it, such as the `gcc.exe` of llvm-mingw that cgo calls,
then finds them. The other programs in that folder of the download are on the
build's `PATH` too.

## Uninstall

Windows refuses to delete a running program. So `oku self uninstall` renames
`oku.exe` to `oku.exe.uninstalled` and starts a hidden `cmd` that deletes it
a few seconds later. Nothing is left after those seconds.
