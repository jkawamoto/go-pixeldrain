English | [日本語](README.ja.md)

# pd (Pixeldrain CLI & MCP Server)

[![Go application](https://github.com/jkawamoto/go-pixeldrain/actions/workflows/ci.yaml/badge.svg)](https://github.com/jkawamoto/go-pixeldrain/actions/workflows/ci.yaml)
[![Go Reference](https://pkg.go.dev/badge/github.com/jkawamoto/go-pixeldrain.svg)](https://pkg.go.dev/github.com/jkawamoto/go-pixeldrain)
[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg?style=flat)](LICENSE)
[![MCP Ready](https://img.shields.io/badge/MCP-Ready-8A2BE2.svg)](https://modelcontextprotocol.io/)

`pd` is a command-line interface, Model Context Protocol (MCP) server, and Go SDK for [Pixeldrain](https://pixeldrain.com/).

It provides an easy way to upload, download, and share files or albums directly from your terminal, shell scripts, and AI workflows without needing to open a browser.

![pd - Pixeldrain CLI & MCP tool](./assets/header.png)

The header image was generated with Muse (Muse Image).

## Features

- **Quick File & Media Sharing**: Upload files from the command line and get a shareable Pixeldrain link instantly. Convenient for sharing AI-generated images, screenshots, or outputs in chats and forums.
- **AI & MCP Integration**: Built-in MCP server (`pd mcp`) that lets AI tools (such as Claude Desktop and Cursor) upload and download files on your behalf.
- **Album Support**: Combine multiple files into a single Pixeldrain album URL with `--album`.
- **End-to-End Encryption**: Encrypt files client-side using [age](https://github.com/FiloSottile/age) or SSH public keys before uploading.
- **Unix Pipeline Friendly**: Pipe data directly from `stdin` or stream entire directories with `tar`.
- **Account Authentication**: Use your [Pixeldrain API key](https://pixeldrain.com/user/api_keys) to upload and manage files.

## Quick Start

### Upload Files & Media

Set your API key, then upload a file to Pixeldrain and receive a download link:

```shell
export PIXELDRAIN_API_KEY="your-api-key"
pd upload artwork.png
# => https://pixeldrain.com/u/xxxxxx
```

You can optionally specify a custom display name using the `path:name` syntax:

```shell
pd upload output_0042.png:cyberpunk-city.png
```

### Create Albums

Pass multiple files to group them into a single album. This is especially handy for collections of generated images or screenshots:

```shell
pd upload --album "Neon Dreams" concept1.png concept2.png concept3.png
# => https://pixeldrain.com/l/xxxxxx
```

### Download Files & Albums

Download files back to your local environment:

```shell
# Download a single file (saved to current directory by default)
pd download https://pixeldrain.com/u/xxxxxx

# Download all files from an album without interactive prompts
pd download --all https://pixeldrain.com/l/xxxxxx

# Specify destination directory or filename
pd download -o ./downloads https://pixeldrain.com/u/xxxxxx
pd download --filename custom.png https://pixeldrain.com/u/xxxxxx

# Resume a partial download or skip files with matching sizes
# (existing files are not overwritten by default)
pd download --continue https://pixeldrain.com/u/xxxxxx

# Overwrite existing files (ignores --continue if both are specified)
pd download --force https://pixeldrain.com/u/xxxxxx
```

## MCP Server (AI Integration)

`pd` includes a built-in [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server, allowing AI agents to upload text, images, and files directly to Pixeldrain.

Start the server via:

```shell
pd mcp
```

### Configuration (Claude Desktop / Cursor)

Add `pixeldrain` to your MCP configuration (e.g. `claude_desktop_config.json`):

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
> Uploads require `PIXELDRAIN_API_KEY` with the necessary permissions. Downloads of public files do not generally require an API key.

### Available MCP Tools:

- `upload_files`: Upload one or more files (images, audio, archives) and return a file or album URL. Each file uses `{name, data}`, where `data` can be a local file path, Base64, or a Base64 data URI.
- `list_recipients`: List configured local public key IDs for encrypted uploads. Start the server with `--age-recipients-dir` and/or `--ssh-recipients-dir`, each containing one public key per `.pub` file. Pass selected IDs as `recipients` to `upload_text` or `upload_files`; GitHub users are not listed and can be specified directly with the `github:` prefix.
- Start `pd mcp --identity-file /path/to/key` to decrypt `.age` downloads with a local age identity or unencrypted SSH private key. MCP does not prompt for SSH key passphrases.
- `upload_text`: Upload plain text or markdown as a file and return a download URL.
- `download_file`: Download a file from Pixeldrain to the local machine.

For encrypted MCP uploads, pass GitHub usernames directly in `recipients`, optionally alongside local IDs from `list_recipients`:

```json
{"text":"Confidential notes", "recipients":["github:octocat", "age:alice.pub"]}
```

GitHub SSH keys are fetched over HTTPS. All supported Ed25519 and RSA keys are used, so anyone holding a matching private key can decrypt the upload; verify the account and key fingerprints through a trusted channel. Unsupported keys are skipped and reported in `warnings`. Omitting `recipients` uploads without encryption; an empty array, lookup failure, or no supported GitHub keys is an error and does not fall back to plaintext.

## Advanced Usage

### Upload from STDIN (Logs, Diffs, Pipelines)

Pass `-` as the path to upload data from standard input (prepend `--` to ensure `-` is not treated as a flag):

```shell
# Upload command output or logs
cat build.log | pd upload -- -:build.log

# Upload a git diff
git diff | pd upload -- -:patch.diff
```

### Upload a Directory

Stream and upload a directory archive directly without creating temporary files on disk:

```shell
tar zcf - ~/Projects/my-app | pd upload -- -:my-app.tar.gz
```

### End-to-End Encryption (E2EE)

Encrypt files locally before uploading with [age](https://github.com/FiloSottile/age) or SSH public keys:

```shell
# Encrypt with an age public key or SSH key
pd upload --recipient "age1..." secret.pdf
pd upload --recipient "ssh-ed25519 AAAA..." secret.pdf
pd upload --recipient "github:octocat" secret.pdf

# Encrypt for multiple recipients using a file
pd upload --recipient-file recipients.txt secret.pdf
```

GitHub recipients use the SSH public keys published at `https://github.com/<username>.keys`. All supported Ed25519 and RSA keys are included, so anyone holding a matching private key can decrypt the file. Verify the GitHub account and key fingerprints through a trusted channel; unsupported key types are skipped with a warning, and the upload fails if no supported keys are available.
_(Uploaded files will automatically have the `.age` extension)._

To decrypt upon download, provide your private key with `--identity`:

Alternatively, set `PD_IDENTITY` to the contents of an age identity or SSH private key. `--identity` takes precedence. Environment variables may be visible to other processes.
Use `--identity -` to read the identity from standard input; passphrase-protected SSH keys require an interactive terminal.

```shell
pd download --identity ~/.ssh/id_ed25519 https://pixeldrain.com/u/xxxxxx
```

### Account Authentication

Uploads require an API key. Provide it via the `--api-key` flag or the `PIXELDRAIN_API_KEY` environment variable:

```shell
export PIXELDRAIN_API_KEY="your-api-key"
pd upload file.zip

# Or via command flag:
pd --api-key "your-api-key" upload file.zip
```

API keys can be generated at [pixeldrain.com/user/api_keys](https://pixeldrain.com/user/api_keys). Give the key the permissions needed for the requested operations; insufficient permissions result in HTTP 403 (`key_permission_denied`).

## Installation

### Homebrew (macOS & Linux)

```shell
brew tap jkawamoto/pixeldrain
brew install pixeldrain
```

### Go Install

```shell
go install github.com/jkawamoto/go-pixeldrain/cmd/pd@latest
```

### Pre-built Binaries

Pre-compiled binaries for macOS, Linux, and Windows are available on [GitHub Releases](https://github.com/jkawamoto/go-pixeldrain/releases).

## Go Library Usage

`go-pixeldrain` also provides a Go client library for the [Pixeldrain REST API](https://pixeldrain.com/api).

The generated client includes filesystem and user API methods; these do not add commands to the CLI or MCP server. See the [Go SDK guide](https://jkawamoto.github.io/go-pixeldrain/docs/sdk/) for authentication and current limitations, and [pkg.go.dev](https://pkg.go.dev/github.com/jkawamoto/go-pixeldrain) for the API reference and examples.

## License

This software is released under the [MIT License](LICENSE).
