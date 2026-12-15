// download_test.go
//
// Copyright (c) 2018-2026 Junpei Kawamoto
//
// This software is released under the MIT License.
//
// http://opensource.org/licenses/mit-license.php

package command

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"filippo.io/age"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/client"
	"github.com/golang/mock/gomock"
	"github.com/urfave/cli/v2"

	"github.com/jkawamoto/go-pixeldrain"
	"github.com/jkawamoto/go-pixeldrain/client/file"
	"github.com/jkawamoto/go-pixeldrain/client/list"
	"github.com/jkawamoto/go-pixeldrain/cmd/pd/auth"
	"github.com/jkawamoto/go-pixeldrain/cmd/pd/command/mock"
	"github.com/jkawamoto/go-pixeldrain/cmd/pd/internal/testutil"
	"github.com/jkawamoto/go-pixeldrain/cmd/pd/status"
	"github.com/jkawamoto/go-pixeldrain/models"
)

func expectMatchFile(t *testing.T, file1, file2 string) {
	t.Helper()

	data1, err := os.ReadFile(file1)
	if err != nil {
		t.Fatal(err)
	}
	data2, err := os.ReadFile(file2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data1, data2) {
		t.Errorf("expect matching %v and %v", file1, file2)
	}
}

type GetFileInfoFunc = func(
	context.Context,
	*file.GetFileInfoParams,
	runtime.ClientAuthInfoWriter,
	...file.ClientOption,
) (*file.GetFileInfoOK, error)

type DownloadFileFunc = func(
	context.Context,
	*file.DownloadFileParams,
	runtime.ClientAuthInfoWriter,
	io.Writer,
	...file.ClientOption,
) (*file.DownloadFileOK, *file.DownloadFilePartialContent, error)

func TestCmdDownload(t *testing.T) {
	apiKey := "test-key"
	identity, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	recipient := identity.Recipient()

	getFileInfo := func(ctx context.Context, encrypted bool) GetFileInfoFunc {
		return func(
			_ context.Context,
			params *file.GetFileInfoParams,
			authInfo runtime.ClientAuthInfoWriter,
			opts ...file.ClientOption,
		) (*file.GetFileInfoOK, error) {
			testutil.ExpectAuthInfoWritesAPIKey(t, authInfo, apiKey)

			info, err := os.Stat(params.ID)
			if err != nil {
				t.Fatal(err)
			}
			ext := ".download"
			if encrypted {
				ext = ext + ".age"
			}
			return &file.GetFileInfoOK{
				Payload: &models.FileInfo{
					ID:   new(params.ID),
					Name: params.ID + ext,
					Size: info.Size(),
				},
			}, nil

		}
	}
	downloadFile := func(ctx context.Context, recipient age.Recipient, startByte int64) DownloadFileFunc {
		return func(
			_ context.Context,
			params *file.DownloadFileParams,
			authInfo runtime.ClientAuthInfoWriter,
			writer io.Writer,
			opts ...file.ClientOption,
		) (*file.DownloadFileOK, *file.DownloadFilePartialContent, error) {
			testutil.ExpectAuthInfoWritesAPIKey(t, authInfo, apiKey)

			f, err := os.Open(params.ID)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
			}()
			if recipient != nil {
				w, err := age.Encrypt(writer, recipient)
				if err != nil {
					t.Fatal(err)
				}
				defer func() {
					if err := w.Close(); err != nil {
						t.Fatal(err)
					}
				}()
				writer = w
			}

			// Handle range requests
			if startByte > 0 {
				if _, err := f.Seek(startByte, io.SeekStart); err != nil {
					t.Fatal(err)
				}
				if _, err = io.Copy(writer, f); err != nil {
					t.Fatal(err)
				}
				return nil, &file.DownloadFilePartialContent{Payload: writer}, nil
			}

			// Normal (non-range) request
			if _, err = io.Copy(writer, f); err != nil {
				t.Fatal(err)
			}

			return &file.DownloadFileOK{
				Payload: writer,
			}, nil, nil
		}
	}

	cases := []struct {
		name      string
		init      func(*testing.T, context.Context, *mock.MockClientService, string)
		args      func(string) []string
		expect    []string
		output    map[string]string
		unchanged string
		exit      int
	}{
		{
			name: "not enough arguments",
			exit: status.InvalidArgument,
		},
		{
			name: "download one file",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				t.Helper()

				m.EXPECT().GetFileInfoContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(getFileInfo(ctx, false))
				m.EXPECT().DownloadFileContext(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(downloadFile(ctx, nil, 0))
			},
			args:   func(dir string) []string { return []string{pixeldrain.DownloadURL("doc.go")} },
			expect: []string{"doc.go"},
		},
		{
			name: "download one file with filename",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				t.Helper()

				m.EXPECT().GetFileInfoContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(getFileInfo(ctx, false))
				m.EXPECT().DownloadFileContext(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(downloadFile(ctx, nil, 0))
			},
			args: func(dir string) []string {
				return []string{"--filename", "renamed.txt", pixeldrain.DownloadURL("doc.go")}
			},
			output: map[string]string{"doc.go": "renamed.txt"},
		},
		{
			name: "download multiple files",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				t.Helper()

				m.EXPECT().
					GetFileInfoContext(gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(getFileInfo(ctx, false)).
					Times(2)
				m.EXPECT().
					DownloadFileContext(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(downloadFile(ctx, nil, 0)).
					Times(2)
			},
			args: func(dir string) []string {
				return []string{pixeldrain.DownloadURL("doc.go"), pixeldrain.DownloadURL("download.go")}
			},
			expect: []string{"doc.go", "download.go"},
		},
		{
			name: "filename with multiple files",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				t.Helper()

				m.EXPECT().GetFileInfoContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(getFileInfo(ctx, false)).Times(2)
			},
			args: func(dir string) []string {
				return []string{"--filename", "renamed.txt", pixeldrain.DownloadURL("doc.go"), pixeldrain.DownloadURL("download.go")}
			},
			exit: status.InvalidArgument,
		},
		{
			name: "download one list",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				t.Helper()

				m.EXPECT().
					GetFileListContext(gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(func(
						_ context.Context,
						params *list.GetFileListParams,
						authInfo runtime.ClientAuthInfoWriter,
						opts ...list.ClientOption,
					) (*list.GetFileListOK, error) {
						testutil.ExpectAuthInfoWritesAPIKey(t, authInfo, apiKey)

						if params.ID != "abc" {
							t.Errorf("expect %v, got %v", "abc", params.ID)
						}

						return &list.GetFileListOK{
							Payload: &models.GetFileListResponse{
								Files: []*models.FileInfo{
									{
										ID:   new("doc.go"),
										Name: "doc.go.download",
									},
									{
										ID:   new("download.go"),
										Name: "download.go.download",
									},
								},
								ID:      params.ID,
								Success: true,
							},
						}, nil
					})

				m.EXPECT().
					DownloadFileContext(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(downloadFile(ctx, nil, 0)).
					Times(2)
			},
			args:   func(dir string) []string { return []string{pixeldrain.ListURL("abc")} },
			expect: []string{"doc.go", "download.go"},
		},
		{
			name: "download one encrypted file",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				t.Helper()

				err := os.WriteFile(filepath.Join(dir, "key.txt"), []byte(identity.String()), 0600)
				if err != nil {
					t.Fatal(err)
				}

				m.EXPECT().GetFileInfoContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(getFileInfo(ctx, true))
				m.EXPECT().
					DownloadFileContext(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(downloadFile(ctx, recipient, 0))
			},
			args: func(dir string) []string {
				return []string{"--identity", filepath.Join(dir, "key.txt"), pixeldrain.DownloadURL("doc.go")}
			},
			expect: []string{"doc.go"},
		},
		{
			name: "existing file without force",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				if err := os.WriteFile(filepath.Join(dir, "doc.go.download"), []byte("original"), 0644); err != nil {
					t.Fatal(err)
				}
				m.EXPECT().GetFileInfoContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(getFileInfo(ctx, false))
			},
			args:      func(dir string) []string { return []string{pixeldrain.DownloadURL("doc.go")} },
			unchanged: "original",
			exit:      status.APIError,
		},
		{
			name: "overwrite existing file with force",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				if err := os.WriteFile(filepath.Join(dir, "doc.go.download"), []byte("original"), 0644); err != nil {
					t.Fatal(err)
				}
				m.EXPECT().GetFileInfoContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(getFileInfo(ctx, false))
				m.EXPECT().DownloadFileContext(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(downloadFile(ctx, nil, 0))
			},
			args:   func(dir string) []string { return []string{"--force", pixeldrain.DownloadURL("doc.go")} },
			expect: []string{"doc.go"},
		},
		{
			name: "overwrite existing file with force and continue",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				if err := os.WriteFile(filepath.Join(dir, "doc.go.download"), []byte("original"), 0644); err != nil {
					t.Fatal(err)
				}
				m.EXPECT().GetFileInfoContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(getFileInfo(ctx, false))
				m.EXPECT().DownloadFileContext(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(downloadFile(ctx, nil, 0))
			},
			args:   func(dir string) []string { return []string{"--force", "--continue", pixeldrain.DownloadURL("doc.go")} },
			expect: []string{"doc.go"},
		},
		{
			name: "download with continue flag",
			init: func(t *testing.T, ctx context.Context, m *mock.MockClientService, dir string) {
				t.Helper()

				docContent, err := os.ReadFile("doc.go")
				if err != nil {
					t.Fatal(err)
				}
				partialSize := len(docContent) / 2
				partialPath := filepath.Join(dir, "doc.go.download")
				if err := os.WriteFile(partialPath, docContent[:partialSize], 0644); err != nil {
					t.Fatal(err)
				}

				m.EXPECT().GetFileInfoContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(getFileInfo(ctx, false))
				m.EXPECT().DownloadFileContext(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(
					requestCtx context.Context,
					params *file.DownloadFileParams,
					authInfo runtime.ClientAuthInfoWriter,
					writer io.Writer,
					opts ...file.ClientOption,
				) (*file.DownloadFileOK, *file.DownloadFilePartialContent, error) {
					// Verify Range header is present and correct for continue download
					if params.Range == nil {
						t.Errorf("Expected Range header to be set for continue download, got nil")
						return nil, nil, errors.New("missing Range header")
					}

					expectedRange := fmt.Sprintf("bytes=%d-", partialSize)
					if *params.Range != expectedRange {
						t.Errorf("Expected Range header %s, got %s", expectedRange, *params.Range)
						return nil, nil, errors.New("incorrect Range header")
					}

					// Use the downloadFile logic with Range validation
					return downloadFile(ctx, nil, int64(partialSize))(requestCtx, params, authInfo, writer, opts...)
				})
			},
			args:   func(dir string) []string { return []string{"--continue", pixeldrain.DownloadURL("doc.go")} },
			expect: []string{"doc.go"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			dir := t.TempDir()

			flagSet := flag.NewFlagSet("download", flag.PanicOnError)
			flagSet.String(FlagDirectory, dir, "")
			flagSet.String(FlagFilename, "", "")
			flagSet.Bool(FlagAll, true, "")
			flagSet.Bool(FlagContinue, false, "")
			flagSet.Bool(FlagForce, false, "")
			flagSet.String(FlagIdentity, "", "")

			var args []string
			if tc.args != nil {
				args = tc.args(dir)
			}
			err := flagSet.Parse(args)
			if err != nil {
				t.Fatal(err)
			}

			c := cli.NewContext(cli.NewApp(), flagSet, nil)
			c.Context = auth.ToContext(c.Context, client.BearerToken(apiKey))

			m := mock.NewMockClientService(ctrl)
			if tc.init != nil {
				tc.init(t, c.Context, m, dir)
			}
			RegisterMock(t, m)

			err = CmdDownload(c)
			if err != nil || tc.exit != 0 {
				var e cli.ExitCoder
				if !errors.As(err, &e) {
					t.Errorf("expect an ExitCoder, got %v", err)
				} else if e.ExitCode() != tc.exit {
					t.Errorf("expect %v, got %v", tc.exit, e.ExitCode())
				}
			}

			for _, name := range tc.expect {
				expectMatchFile(t, name, filepath.Join(dir, name+".download"))
			}
			for source, name := range tc.output {
				expectMatchFile(t, source, filepath.Join(dir, name))
			}
			if tc.unchanged != "" {
				data, err := os.ReadFile(filepath.Join(dir, "doc.go.download"))
				if err != nil || string(data) != tc.unchanged {
					t.Errorf("existing file changed: %q, %v", data, err)
				}
			}
		})
	}
}
