// download.go
//
// Copyright (c) 2018-2026 Junpei Kawamoto
//
// This software is released under the MIT License.
//
// http://opensource.org/licenses/mit-license.php

package command

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rsa"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"filippo.io/age"
	"filippo.io/age/agessh"
	"github.com/AlecAivazis/survey/v2"
	"github.com/AlecAivazis/survey/v2/terminal"
	"github.com/cheggaaa/pb/v3"
	"github.com/go-openapi/swag/conv"
	"github.com/urfave/cli/v2"
	"golang.org/x/crypto/ssh"

	"github.com/jkawamoto/go-pixeldrain"
	"github.com/jkawamoto/go-pixeldrain/client/file"
	"github.com/jkawamoto/go-pixeldrain/client/list"
	"github.com/jkawamoto/go-pixeldrain/cmd/pd/auth"
	"github.com/jkawamoto/go-pixeldrain/cmd/pd/status"
	"github.com/jkawamoto/go-pixeldrain/models"
)

// getID returns the ID from a URL.
func getID(url string) string {
	return url[strings.LastIndex(url, "/")+1:]
}

func downloadURL(ctx *cli.Context, url string) (*models.FileInfo, error) {
	res, err := pixeldrain.Default.File.GetFileInfoContext(
		ctx.Context,
		file.NewGetFileInfoParamsWithTimeout(0).WithID(getID(url)),
		auth.Extract(ctx.Context),
	)
	if err != nil {
		return nil, pixeldrain.NewError(err)
	}

	return res.Payload, nil
}

func download(ctx *cli.Context, info *models.FileInfo, dir, filename string, identities []age.Identity) (err error) {
	var encrypted bool
	if strings.HasSuffix(info.Name, AgeExt) && len(identities) != 0 {
		info.Name = strings.TrimSuffix(info.Name, AgeExt)
		encrypted = true
	}

	name := info.Name
	if filename != "" {
		name = filename
	}
	filePath := filepath.Join(dir, name)

	var resumeFrom int64 = 0
	var openFlags int = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if !ctx.Bool(FlagContinue) && !ctx.Bool(FlagForce) {
		openFlags |= os.O_EXCL
	}

	// Handle resume logic when continue flag is set
	if ctx.Bool(FlagContinue) && !ctx.Bool(FlagForce) {
		if stat, err := os.Stat(filePath); err == nil {
			if stat.Size() == info.Size {
				// File already complete, skip
				_, err = fmt.Fprintf(ctx.App.ErrWriter, "%s (skipped)\n", name)
				return err
			} else if stat.Size() < info.Size && !encrypted {
				// Resume from current position
				resumeFrom = stat.Size()
				openFlags = os.O_WRONLY | os.O_APPEND
			}
		}
	}

	var w io.WriteCloser
	w, err = os.OpenFile(filePath, openFlags, 0644)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, w.Close())
	}()
	if encrypted {
		w = Decrypt(w, identities)
	}

	// Set up progress bar
	bar := pb.New64(info.Size)
	bar.Set(pb.SIBytesPrefix, true)
	bar.Set("prefix", name+" ")
	bar.SetWriter(ctx.App.ErrWriter)
	if resumeFrom > 0 {
		bar.SetCurrent(resumeFrom)
	}
	bar.Start()
	defer bar.Finish()

	// Prepare download parameters
	params := file.NewDownloadFileParamsWithTimeout(0).WithID(conv.Value(info.ID))

	// Set Range header if resuming
	if resumeFrom > 0 {
		rangeHeader := fmt.Sprintf("bytes=%d-", resumeFrom)
		params = params.WithRange(&rangeHeader)
	}

	_, _, err = pixeldrain.Default.File.DownloadFileContext(
		ctx.Context,
		params,
		auth.Extract(ctx.Context),
		bar.NewProxyWriter(w),
	)
	if err != nil {
		return pixeldrain.NewError(err)
	}
	return nil
}

func CmdDownload(c *cli.Context) error {
	if c.NArg() == 0 {
		return cli.Exit(fmt.Sprintf("expected at least 1 argument but %d given", c.NArg()), status.InvalidArgument)
	}

	var identities []age.Identity
	if name := c.String(FlagIdentity); name != "" {
		var res []age.Identity
		var err error
		if name == "-" {
			res, err = parseIdentityReader(c, c.App.Reader)
		} else {
			res, err = parseIdentityFile(c, name)
		}
		if err != nil {
			return cli.Exit(err, status.InvalidArgument)
		}
		identities = res
	} else if value := os.Getenv("PD_IDENTITY"); value != "" {
		var err error
		identities, err = parseIdentity(c, []byte(value))
		if err != nil {
			return cli.Exit("invalid PD_IDENTITY", status.InvalidArgument)
		}
	}

	dir := c.String(FlagDirectory)
	filename := c.String(FlagFilename)
	var files []*models.FileInfo
	var err error
	for _, url := range c.Args().Slice() {
		isList, err := pixeldrain.IsListURL(url)
		if err != nil {
			return cli.Exit(err, status.InvalidArgument)
		}

		// if the given URL doesn't points a list, download it and continue.
		if !isList {
			var f *models.FileInfo
			f, err = downloadURL(c, url)
			if err != nil {
				return cli.Exit(err, status.APIError)
			}
			files = append(files, f)
			continue
		}

		res, err := pixeldrain.Default.List.GetFileListContext(
			c.Context,
			list.NewGetFileListParamsWithTimeout(0).WithID(getID(url)),
			auth.Extract(c.Context),
		)
		if err != nil {
			return cli.Exit(pixeldrain.NewError(err), status.APIError)
		}

		all := c.Bool(FlagAll)
		r, ok := c.App.Reader.(terminal.FileReader)
		if !ok {
			all = true
		}
		w, ok := c.App.Writer.(terminal.FileWriter)
		if !ok {
			all = true
		}
		if all {
			files = append(files, res.Payload.Files...)
			continue
		}

		prompt := &survey.MultiSelect{
			Message: "Which files do you want to download:",
			Options: make([]string, len(res.Payload.Files)),
		}
		for i, f := range res.Payload.Files {
			prompt.Options[i] = f.Name
		}

		var names []string
		if err = survey.AskOne(prompt, &names, survey.WithStdio(r, w, c.App.ErrWriter)); err != nil {
			return cli.Exit(err, status.IOError)
		}
		for _, f := range res.Payload.Files {
			if slices.Contains(names, f.Name) {
				files = append(files, f)
			}
		}
	}

	if filename != "" && len(files) != 1 {
		return cli.Exit("--filename can only be used when downloading exactly one file", status.InvalidArgument)
	}
	for _, f := range files {
		if err = download(c, f, dir, filename, identities); err != nil {
			return cli.Exit(err, status.APIError)
		}
	}

	return nil
}

func parseIdentityFile(c *cli.Context, name string) (_ []age.Identity, err error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()
	return parseIdentityReader(c, f)
}

func parseIdentityReader(c *cli.Context, r io.Reader) ([]age.Identity, error) {
	data, err := io.ReadAll(io.LimitReader(r, 1<<24+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 1<<24 {
		return nil, errors.New("identities file is too long")
	}
	return parseIdentity(c, data)
}

func parseIdentity(c *cli.Context, data []byte) ([]age.Identity, error) {
	if !bytes.HasPrefix(data, []byte("-----BEGIN ")) {
		return age.ParseIdentities(bytes.NewReader(data))
	}
	identity, err := agessh.ParseIdentity(data)
	if _, ok := errors.AsType[*ssh.PassphraseMissingError](err); ok {
		r, rok := c.App.Reader.(terminal.FileReader)
		w, wok := c.App.Writer.(terminal.FileWriter)
		if !rok || !wok {
			return nil, errors.New("a terminal is required to enter the SSH key passphrase")
		}
		var passphrase string
		if err := survey.AskOne(&survey.Password{Message: "SSH key passphrase:"}, &passphrase, survey.WithStdio(r, w, c.App.ErrWriter)); err != nil {
			return nil, err
		}
		key, err := ssh.ParseRawPrivateKeyWithPassphrase(data, []byte(passphrase))
		if err != nil {
			return nil, err
		}
		switch key := key.(type) {
		case *ed25519.PrivateKey:
			identity, err = agessh.NewEd25519Identity(*key)
		case ed25519.PrivateKey:
			identity, err = agessh.NewEd25519Identity(key)
		case *rsa.PrivateKey:
			identity, err = agessh.NewRSAIdentity(key)
		default:
			return nil, fmt.Errorf("unsupported SSH identity type: %T", key)
		}
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	return []age.Identity{identity}, nil
}
