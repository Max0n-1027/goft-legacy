# Changes from the original goft

[日本語](changes-ja.md) · [Documentation](README.md)

This version is [goft](https://github.com/Max0n-1027/goft) v0.6.1 (commit `9fd7f7f`), changed so that it also runs on Windows 7. The configuration, the commands and the format of the log are the same, and a `goft.yaml` written for v0.6.1 works as it is.

## What goft does differently

| | Original v0.6.1 | This version |
|---|---|---|
| Starting on Windows 7 | Ends as soon as it starts | Runs, when built with [`build-win7.sh`](windows7.md#building) |
| Colours on Windows | Sent to every console, so Windows 7 shows codes such as `[32m` | Sent only to a console that accepts them; goft turns the support on where it is off |
| A lock file whose path is longer than 260 characters, on Windows 7 | Cannot be opened, and the job does not start | Opened like any other |
| A file another program holds, on Windows | Recognised by the English text of the error | Recognised by the error code, whatever language Windows uses |
| `golang.org/x/crypto` | v0.55.0 | v0.56.0, which fixes two ways to hang an SSH connection (CVE-2026-78662 and CVE-2026-56855) |
| Go needed to build it | 1.25 or later | 1.26 or later, as `golang.org/x/crypto` v0.56.0 asks for |

All but the first and third rows apply to the other systems too, where they concern them.

## What was added around it

- **`build-win7.sh`** downloads a fork of Go that supports Windows 7, checks its SHA-256 and builds `build/windows/386/goft.exe`. With `--tests` it also packs the tests to run on Windows 7.
- **Tests.** The ssh-agent used in the tests listens on a named pipe where Windows has no Unix sockets, so those tests run on Windows 7 as well. The choice of colours has tests of its own.
- **Releases.** Only the Windows 7 build is released here, where the original releases Linux, macOS and Windows on amd64 and arm64.
- **Documentation.** [Windows 7](windows7.md) and this page.

The module is still called `github.com/Max0n-1027/goft`, so that changes can be brought over from the original. `go install` therefore installs the original; this version is built with `build-win7.sh`.

## What has been checked

On 64-bit Windows 7 SP1, in December 2026:

- the tests of every package
- a transfer between local directories, with Japanese file names
- running as a service: starting, transferring, stopping in the middle of a transfer, and restarting after a failure

Not checked:

- 32-bit Windows 7
- SMB, the Credential Manager, and FTP, FTPS and SFTP servers other than those in the tests
- a service that starts with Windows, runs as an account other than LocalSystem, or is stopped by Windows shutting down
- the colours on Windows 10 and later

**Known problem.** On Windows 7, asking the ssh-agent for its keys sometimes stalled until `connect_timeout`, and an SFTP job failed with `ssh-agent ...: i/o timeout`. It was rare, and seen while the machine was busy; the cause is not known. A job that does not need the agent avoids it with `use_ssh_agent: false`.
