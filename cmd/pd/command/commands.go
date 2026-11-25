// commands.go
//
// Copyright (c) 2018-2026 Junpei Kawamoto
//
// This software is released under the MIT License.
//
// http://opensource.org/licenses/mit-license.php

package command

import (
	"github.com/urfave/cli/v2"
)

const (
	// FlagAlbumName is the flag name to specify an album name.
	FlagAlbumName = "album"
	// FlagDirectory is the flag name to specify an output directory where downloaded files will be stored.
	FlagDirectory = "dir"
	// FlagFilename is the flag name to specify the output filename.
	FlagFilename = "filename"
	// FlagAll is the flag to download all files in a list.
	FlagAll = "all"
	// FlagContinue is the flag to continue downloading by skipping files that already exist with matching sizes.
	FlagContinue = "continue"
	// FlagForce is the flag to overwrite existing files.
	FlagForce = "force"
	// FlagRecipient is the flag to specify recipient's public key.
	FlagRecipient = "recipient"
	// FlagRecipientFile is the flag to specify a path to the file that contains recipients' public keys.
	FlagRecipientFile = "recipient-file"
	// FlagIdentity is the flag to specify a path to the file that contains the user's private keys.
	FlagIdentity = "identity"
)

// Commands manage sub commands.
var Commands = []*cli.Command{
	{
		Name:  "upload",
		Usage: "Upload files",
		Description: "Upload files specified by the given paths. Each path can have an optional name. " +
			"If a name is given, uploaded file will be renamed with it.\n\n" +
			"If recipients are specified by --recipient and/or --recipient-file flags, " +
			"files will be encrypted before being uploaded.\n\n" +
			"A recipient can be an age public key (\"age1...\" or \"age1pq1...\") " +
			"or an SSH public key (\"ssh-ed25519 AAAA...\", \"ssh-rsa AAAA...\"), " +
			"or a GitHub username prefixed with \"github:\". All supported SSH keys from the GitHub user are used.\n\n" +
			"A recipient file contains one or more recipients, one per line. " +
			"Empty lines and lines starting with \"#\" are ignored as comments. " +
			"Hybrid age keys cannot be combined with non-post-quantum recipients. " +
			"GitHub keys are fetched from github.com over HTTPS; verify recipients out of band.",
		ArgsUsage: "<path[:name]>...",
		Action:    CmdUpload,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name: FlagAlbumName,
				Usage: "If multiple files are uploaded, an album consisting of those files will be created. " +
					"This flag can specifies the album `NAME`.",
			},
			&cli.StringSliceFlag{
				Name:     FlagRecipient,
				Aliases:  []string{"r"},
				Category: "End-to-end encryption",
				Usage:    "Encrypt to `RECIPIENT` (age/SSH public key or github:USER). Can be repeated.",
			},
			&cli.StringFlag{
				Name:     FlagRecipientFile,
				Aliases:  []string{"R"},
				Category: "End-to-end encryption",
				Usage:    "Encrypt to recipients listed at `PATH`.",
			},
		},
	}, {
		Name:  "download",
		Usage: "Download files",
		Description: "Download files associated with the given URLs. " +
			"If the URL refers an album, you will be asked which file you want to download.\n\n" +
			"If a downloading file has extension \".age\" and an identity is specified with --identity or PD_IDENTITY, " +
			"the file will be decrypted.\n\n" +
			"An identity file contains one or more secret keys (\"AGE-SECRET-KEY-1...\"), one per line, " +
			"or an SSH key. " +
			"Empty lines and lines starting with \"#\" are ignored as comments.",
		ArgsUsage: "<URL>...",
		Action:    CmdDownload,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        FlagDirectory,
				Aliases:     []string{"o"},
				Usage:       "`path` to the directory where downloaded files will be stored",
				DefaultText: ".",
			},
			&cli.StringFlag{
				Name:  FlagFilename,
				Usage: "override the downloaded file `name` (only valid for one file)",
			},
			&cli.BoolFlag{
				Name:  FlagAll,
				Usage: "if an album URL is given, download all files in it",
			},
			&cli.BoolFlag{
				Name:    FlagContinue,
				Aliases: []string{"C"},
				Usage:   "continue downloading by skipping files that already exist with matching sizes",
			},
			&cli.BoolFlag{
				Name:  FlagForce,
				Usage: "overwrite existing files and ignore --continue when both flags are specified",
			},
			&cli.StringFlag{
				Name:     FlagIdentity,
				Aliases:  []string{"i"},
				Category: "End-to-end encryption",
				Usage:    "Use the identity file at `PATH`, or - for standard input (overrides PD_IDENTITY).",
			},
		},
	}, {
		Name:   "mcp",
		Usage:  "Run as an MCP server",
		Action: CmdMCP,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "age-recipients-dir", Usage: "Directory containing age public key .pub files"},
			&cli.StringFlag{Name: "ssh-recipients-dir", Usage: "Directory containing SSH public key .pub files"},
			&cli.StringFlag{Name: "identity-file", Usage: "Use the age or unencrypted SSH identity file at `PATH` for downloads (overrides PD_IDENTITY)"},
		},
	},
}
