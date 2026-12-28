# Windows 7

[日本語](windows7-ja.md) · [Documentation](README.md)

goft also builds for 32-bit Windows 7 (x86). The same binary runs on the 64-bit one. It takes the same configuration and has the same commands as on any other system; this page is about what differs.

The ordinary Windows binaries do not start on Windows 7, which Go stopped supporting with 1.21. The one described here is built with [go-legacy-win7](https://github.com/thongtech/go-legacy-win7), a fork of Go that keeps the support.

The [releases page](https://github.com/Max0n-1027/goft-legacy/releases) has it ready to use.

## Building

On Linux (amd64):

```bash
./build-win7.sh
```

This writes `build/windows/386/goft.exe`, a single file with nothing to install beside it. The first run downloads the fork (about 61 MB), checks its SHA-256 and unpacks it under `.toolchain/`. A Go already installed is neither used nor changed. On another system, unpack the fork yourself and name its directory in `GOROOT_WIN7`.

The processor has to have SSE2, as every one since the Pentium 4 does.

## What differs

- **Colours.** The console of Windows 7 cannot show the colours goft uses, so the output is plain. Current versions of Windows show them.
- **ssh-agent.** Windows 7 does not come with the OpenSSH Authentication Agent service. Where OpenSSH for Windows has been installed, goft finds its agent as it does elsewhere; the pipe of another agent goes in [`ssh_agent`](sftp.md#ssh-agent). Unix sockets do not exist there. If a job that does not need the agent fails with `ssh-agent ...: i/o timeout`, set `use_ssh_agent: false`.
- **FTPS.** Certificates are checked against the roots Windows holds. A machine that has not been updated for long may lack the one your server's certificate leads to; name it in [`ca_file`](connections.md) then.
- **Encryption.** TLS and SSH are goft's own rather than Windows', so TLS 1.2 and 1.3 work without changing any setting of Windows.

[Running as a service](service.md#windows) applies as it is.

## Testing

The tests can be built on one machine and run on another:

```bash
./build-win7.sh --tests
```

Unpack `build/goft-win7-tests.zip` on Windows 7 and run `run-tests.bat`. It prints `FAILED` under every package whose tests failed, and leaves the details in `results.txt`.
