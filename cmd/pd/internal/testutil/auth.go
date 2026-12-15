// auth_test.go
//
// Copyright (c) 2018-2026 Junpei Kawamoto
//
// This software is released under the MIT License.
//
// http://opensource.org/licenses/mit-license.php

package testutil

import (
	"strings"
	"testing"

	"github.com/go-openapi/runtime"
)

func ExpectAuthInfoWritesAPIKey(t *testing.T, authInfo runtime.ClientAuthInfoWriter, apiKey string) {
	t.Helper()

	req := &runtime.TestClientRequest{}
	if err := authInfo.AuthenticateRequest(req, nil); err != nil {
		t.Fatal(err)
	}
	if s := strings.TrimPrefix(req.Headers.Get(runtime.HeaderAuthorization), "Bearer "); apiKey != s {
		t.Errorf("expect api key, got %v", string(s))
	}
}
