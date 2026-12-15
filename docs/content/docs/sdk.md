---
title: "Go SDK"
weight: 5
---

`go-pixeldrain` provides a Go client generated from its [OpenAPI specification](https://github.com/jkawamoto/go-pixeldrain/blob/main/openapi.yaml) for the [Pixeldrain REST API](https://pixeldrain.com/api).

---

## Installation

Add the library to your Go module:

```shell
go get github.com/jkawamoto/go-pixeldrain
```

---

## API coverage

The generated client groups methods under `File`, `List`, `Filesystem`, and `User`. The filesystem methods cover reads, uploads, modifications, and deletion. User methods include account settings, usage statistics, invoices, sessions, and two-factor authentication.

The filesystem GET response is not currently exposed by the generated client: its success response types have no payload, so they cannot be used to retrieve file contents or directory information. Some user responses are generic objects rather than typed models. Consult the [OpenAPI specification](https://github.com/jkawamoto/go-pixeldrain/blob/main/openapi.yaml) for the available parameters and response types.

These are Go client methods, not additional `pd` commands or MCP tools.

## Authentication and account access

User methods require an API key except for login. Pass the key as a bearer token or as the password in HTTP Basic authentication; an empty username is accepted. The key must have the permission required by the operation. Some sensitive operations, including managing sessions and two-factor authentication, require a session created by logging in on the website.

For example, fetch the authenticated account:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    httptransport "github.com/go-openapi/runtime/client"
    "github.com/jkawamoto/go-pixeldrain"
    "github.com/jkawamoto/go-pixeldrain/client/user"
)

func main() {
    result, err := pixeldrain.Default.User.GetUserContext(
        context.Background(),
        user.NewGetUserParams(),
        httptransport.BearerToken(os.Getenv("PIXELDRAIN_API_KEY")),
    )
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(result.Payload)
}
```

Filesystem access requires an eligible paid subscription. A path begins with `me` for the authenticated user's filesystem or a shared ID; access to shared paths depends on their permissions. The generated filesystem methods do not take a per-call authentication argument. To authenticate them, configure default authentication on their underlying transport. See the [official filesystem documentation](https://docs.pixeldrain.com/filesystem/) and [API documentation](https://pixeldrain.com/api) for permissions and operation-specific restrictions.

---

## Documentation & API Reference

- Full Go package documentation and API references are hosted on [pkg.go.dev/github.com/jkawamoto/go-pixeldrain](https://pkg.go.dev/github.com/jkawamoto/go-pixeldrain).
- Source code and examples are available on [GitHub](https://github.com/jkawamoto/go-pixeldrain).
