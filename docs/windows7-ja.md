# Windows 7

[English](windows7.md) · [ドキュメント](README-ja.md)

goft は 32 ビット版の Windows 7（x86）向けにもビルドできます。同じ実行ファイルが 64 ビット版でも動きます。設定もコマンドもほかの環境と同じです。このページでは、違うところだけを説明します。

通常の Windows 用の実行ファイルは、Windows 7 では起動しません。Go が 1.21 で Windows 7 への対応をやめたためです。ここで説明する実行ファイルは、対応を続けている Go のフォーク [go-legacy-win7](https://github.com/thongtech/go-legacy-win7) でビルドします。

ビルド済みのものが[リリースページ](https://github.com/Max0n-1027/goft-legacy/releases)にあります。

## ビルド

Linux（amd64）で実行します。

```bash
./build-win7.sh
```

`build/windows/386/goft.exe` ができます。単一のファイルで、ほかに入れるものはありません。初回はフォーク（約 61 MB）をダウンロードし、SHA-256 を確かめてから `.toolchain/` に展開します。インストール済みの Go は使わず、変更もしません。ほかの環境では、フォークを自分で展開し、そのディレクトリを `GOROOT_WIN7` に指定してください。

CPU には SSE2 が必要です。Pentium 4 以降ならどれも対応しています。

## 違うところ

- **色。** Windows 7 のコンソールは goft が使う色を表示できないので、色なしで出力します。現在の Windows では色が付きます。
- **ssh-agent。** Windows 7 には OpenSSH Authentication Agent サービスが付属していません。OpenSSH for Windows を入れてあれば、ほかの環境と同じように、goft がそのエージェントを見つけて使います。ほかのエージェントを使うときは、そのパイプを [`ssh_agent`](sftp-ja.md#ssh-agent) に書いてください。Unix ソケットは使えません。エージェントが要らないジョブが `ssh-agent ...: i/o timeout` で失敗するときは、`use_ssh_agent: false` にしてください。
- **FTPS。** 証明書は、Windows が持つルート証明書で確かめます。長く更新していないマシンには、サーバーの証明書に必要なルート証明書がないことがあります。その場合は [`ca_file`](connections-ja.md) に指定してください。
- **暗号化。** TLS と SSH は Windows の機能ではなく goft 自身が処理します。Windows の設定を変えなくても TLS 1.2 と 1.3 を使えます。

[サービスとして動かす](service-ja.md#windows)方法は、そのまま使えます。

## テスト

テストは、ビルドしたマシンとは別のマシンで実行できます。

```bash
./build-win7.sh --tests
```

`build/goft-win7-tests.zip` を Windows 7 で展開し、`run-tests.bat` を実行します。テストが失敗したパッケージには `FAILED` と表示し、詳細は `results.txt` に残します。
