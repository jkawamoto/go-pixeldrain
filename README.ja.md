[English](README.md) | 日本語

# pd (Pixeldrain CLI & MCP Server)

[![Go application](https://github.com/jkawamoto/go-pixeldrain/actions/workflows/ci.yaml/badge.svg)](https://github.com/jkawamoto/go-pixeldrain/actions/workflows/ci.yaml)
[![Go Reference](https://pkg.go.dev/badge/github.com/jkawamoto/go-pixeldrain.svg)](https://pkg.go.dev/github.com/jkawamoto/go-pixeldrain)
[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg?style=flat)](LICENSE)
[![MCP Ready](https://img.shields.io/badge/MCP-Ready-8A2BE2.svg)](https://modelcontextprotocol.io/)

`pd` は、[Pixeldrain](https://pixeldrain.com/) のコマンドラインインターフェース、Model Context Protocol（MCP）サーバー、Go SDK です。

ブラウザを開かずに、ターミナルやシェルスクリプト、AI ワークフローからファイルやアルバムをアップロード、ダウンロード、共有できます。

<div align="center">
  <img
    src="./assets/header.png"
    alt="pd - Pixeldrain CLI & MCP tool"
    width="100%"
  />
  <small>ヘッダ画像は Muse（Muse Image）で生成しました。</small>
</div>

## 特徴

- **ファイルやメディアの共有**: コマンドラインからファイルをアップロードし、共有用の Pixeldrain リンクを取得できます。AI 生成画像やスクリーンショット、実行結果をチャットやフォーラムで共有する際に便利です。
- **AI・MCP 連携**: 内蔵の MCP サーバー（`pd mcp`）を通じて、Claude Desktop や Cursor などの AI ツールからファイルをアップロード、ダウンロードできます。
- **アルバム**: `--album` で複数のファイルをまとめ、一つの Pixeldrain アルバム URL を取得できます。
- **エンドツーエンド暗号化**: [age](https://github.com/FiloSottile/age) または SSH の公開鍵を使い、アップロード前にクライアント側でファイルを暗号化できます。
- **Unix パイプラインへの対応**: 標準入力からデータを直接渡したり、`tar` でディレクトリ全体をストリームとして渡したりできます。
- **アカウント認証**: [Pixeldrain API キー](https://pixeldrain.com/user/api_keys)を使ってファイルをアップロードし、管理できます。

## クイックスタート

### ファイルやメディアのアップロード

API キーを設定し、ファイルを Pixeldrain にアップロードしてダウンロードリンクを取得します。

```shell
export PIXELDRAIN_API_KEY="your-api-key"
pd upload artwork.png
# => https://pixeldrain.com/u/xxxxxx
```

`path:name` の形式で表示名を指定することもできます。

```shell
pd upload output_0042.png:cyberpunk-city.png
```

### アルバムの作成

複数のファイルを渡すと、一つのアルバムにまとめられます。生成した画像やスクリーンショットをまとめるときに便利です。

```shell
pd upload --album "Neon Dreams" concept1.png concept2.png concept3.png
# => https://pixeldrain.com/l/xxxxxx
```

### ファイルやアルバムのダウンロード

ファイルをローカル環境にダウンロードします。

```shell
# ファイルを一つダウンロード（デフォルトではカレントディレクトリに保存）
pd download https://pixeldrain.com/u/xxxxxx

# 確認プロンプトを表示せず、アルバム内の全ファイルをダウンロード
pd download --all https://pixeldrain.com/l/xxxxxx

# 保存先ディレクトリまたはファイル名を指定
pd download -o ./downloads https://pixeldrain.com/u/xxxxxx
pd download --filename custom.png https://pixeldrain.com/u/xxxxxx

# 未完了のダウンロードを再開、または同一サイズの既存ファイルをスキップ
# （デフォルトでは既存ファイルは上書きされません）
pd download --continue https://pixeldrain.com/u/xxxxxx

# 既存ファイルを上書き（--continue と同時指定時は --continue を無視）
pd download --force https://pixeldrain.com/u/xxxxxx
```

## MCP サーバー（AI 連携）

`pd` には [Model Context Protocol（MCP）](https://modelcontextprotocol.io/) サーバーが組み込まれており、AI エージェントからテキストや画像、ファイルを Pixeldrain に直接アップロードできます。

次のコマンドでサーバーを起動します。

```shell
pd mcp
```

### 設定（Claude Desktop / Cursor）

MCP の設定ファイル（`claude_desktop_config.json` など）に `pixeldrain` を追加します。

```json
{
  "mcpServers": {
    "pixeldrain": {
      "command": "pd",
      "args": ["mcp"],
      "env": {
        "PIXELDRAIN_API_KEY": "your_api_key_here"
      }
    }
  }
}
```

> [!NOTE]
> アップロードには、必要な権限を持つ `PIXELDRAIN_API_KEY` の設定が必要です。公開ファイルのダウンロードには通常 API キーは必要ありません。

### 利用できる MCP ツール

- `upload_files`: 一つ以上のファイル（画像、音声、アーカイブ）をアップロードし、ファイルまたはアルバムの URL を返します。各ファイルは `{name, data}` で指定し、`data` にはローカルファイルのパス、Base64、または Base64 データ URI を使用できます。
- `list_recipients`: 暗号化アップロード用に設定されたローカル公開鍵 ID を一覧表示します。`--age-recipients-dir` または `--ssh-recipients-dir`、あるいは両方を指定してサーバーを起動します。各ディレクトリには、一つの `.pub` ファイルにつき一つの公開鍵を置きます。選択した ID は、`upload_text` または `upload_files` の `recipients` に渡します。GitHub ユーザーは一覧に表示されず、`github:` 接頭辞を付けて直接指定できます。
- `pd mcp --identity-file /path/to/key` でサーバーを起動すると、ローカルの age 秘密鍵または暗号化されていない SSH 秘密鍵を使って、ダウンロードした `.age` ファイルを復号できます。MCP は SSH 鍵のパスフレーズを入力するプロンプトを表示しません。
- `upload_text`: プレーンテキストまたは Markdown をファイルとしてアップロードし、ダウンロード URL を返します。
- `download_file`: Pixeldrain からローカルマシンにファイルをダウンロードします。

MCP で暗号化してアップロードするには、`recipients` に GitHub ユーザー名を直接指定できます。`list_recipients` のローカル ID と組み合わせることもできます。

```json
{"text":"秘密のメモ", "recipients":["github:octocat", "age:alice.pub"]}
```

GitHub の SSH 公開鍵は HTTPS 経由で取得されます。対応する Ed25519 鍵と RSA 鍵はすべて受信者となるため、一致する秘密鍵を持つ人は誰でも復号できます。機密情報を送る前に、信頼できる別の経路でアカウントと鍵のフィンガープリントを確認してください。非対応鍵は除外され、`warnings` に報告されます。`recipients` を省略すると暗号化されずにアップロードされます。空配列、鍵の取得失敗、対応鍵がない場合はエラーとなり、暗号化なしでのアップロードには切り替わりません。

## 応用的な使い方

### 標準入力からのアップロード（ログ、差分、パイプライン）

パスに `-` を指定すると、標準入力からデータをアップロードできます。`-` がフラグとして扱われないよう、手前に `--` を指定します。

```shell
# コマンドの出力やログをアップロード
cat build.log | pd upload -- -:build.log

# Git の差分をアップロード
git diff | pd upload -- -:patch.diff
```

### ディレクトリのアップロード

ディスクに一時ファイルを作成せず、ディレクトリのアーカイブをストリームとして直接アップロードします。

```shell
tar zcf - ~/Projects/my-app | pd upload -- -:my-app.tar.gz
```

### エンドツーエンド暗号化（E2EE）

[age](https://github.com/FiloSottile/age) または SSH の公開鍵を使い、アップロード前にローカルでファイルを暗号化します。

```shell
# age の公開鍵または SSH 鍵で暗号化
pd upload --recipient "age1..." secret.pdf
pd upload --recipient "ssh-ed25519 AAAA..." secret.pdf
pd upload --recipient "github:octocat" secret.pdf

# ファイルを使って複数の受信者向けに暗号化
pd upload --recipient-file recipients.txt secret.pdf
```

GitHub の受信者には `https://github.com/<username>.keys` で公開されている SSH 鍵を使います。対応する Ed25519 鍵と RSA 鍵はすべて含まれるため、一致する秘密鍵を持つ人は誰でも復号できます。信頼できる別の経路で GitHub アカウントと鍵のフィンガープリントを確認してください。非対応の鍵種別は警告付きで除外され、対応鍵がない場合はアップロードに失敗します。

アップロードされるファイルには、自動的に `.age` 拡張子が付きます。

ダウンロード時に復号するには、`--identity` で秘密鍵を指定します。

代わりに環境変数 `PD_IDENTITY` に age 秘密鍵または SSH 秘密鍵の内容を指定できます。`--identity` が優先されます。環境変数は他のプロセスから見える場合があります。
`--identity -` を指定すると、標準入力から秘密鍵を読み取ります。パスフレーズ付き SSH 秘密鍵には対話端末が必要です。

```shell
pd download --identity ~/.ssh/id_ed25519 https://pixeldrain.com/u/xxxxxx
```

### アカウント認証

アップロードには API キーが必要です。`--api-key` フラグまたは `PIXELDRAIN_API_KEY` 環境変数で指定します。

```shell
export PIXELDRAIN_API_KEY="your-api-key"
pd upload file.zip

# またはコマンドのフラグで指定
pd --api-key "your-api-key" upload file.zip
```

API キーは [pixeldrain.com/user/api_keys](https://pixeldrain.com/user/api_keys) で生成できます。実行する操作に必要な権限をキーに付与してください。権限が不足すると HTTP 403（`key_permission_denied`）が返されます。

## インストール

### Homebrew（macOS・Linux）

```shell
brew tap jkawamoto/pixeldrain
brew install pixeldrain
```

### Go Install

```shell
go install github.com/jkawamoto/go-pixeldrain/cmd/pd@latest
```

### ビルド済みバイナリ

macOS、Linux、Windows 向けのビルド済みバイナリを [GitHub Releases](https://github.com/jkawamoto/go-pixeldrain/releases) で公開しています。

## Go ライブラリの使い方

`go-pixeldrain` は、[Pixeldrain REST API](https://pixeldrain.com/api) の Go クライアントライブラリも提供しています。

生成されたクライアントには、ファイルシステムとユーザー管理の API メソッドも含まれます。これらのメソッドは、CLI や MCP サーバーのコマンドとしては提供されていません。認証方法と現在の制約は [Go SDK ガイド](https://jkawamoto.github.io/go-pixeldrain/docs/sdk/)を、API リファレンスと使用例は [pkg.go.dev](https://pkg.go.dev/github.com/jkawamoto/go-pixeldrain) を参照してください。

## ライセンス

このソフトウェアは [MIT License](LICENSE) の下で公開されています。
