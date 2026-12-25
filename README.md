# go-httpi

A tiny Go package that defines a common `httpi.Doer` interface used across my
projects, along with a shared cache-key header constant.

[![Go Reference](https://pkg.go.dev/badge/github.com/yuce/go-httpi.svg)](https://pkg.go.dev/github.com/yuce/go-httpi)

## Why?

Most HTTP helpers are written against a minimal `Doer` interface instead of a
concrete `*http.Client`, so they can work with anything that performs requests:

- `*http.Client`
- `http.Transport`
- caching / retrying / instrumenting wrapper clients
- test doubles

`go-httpi` gives you that interface (and one shared constant) in a single,
dependency-free package.

## Installation

```sh
go get github.com/yuce/go-httpi
```

Requires Go 1.24 or later.

## Usage

```go
package main

import (
	"net/http"

	"github.com/yuce/go-httpi"
)

// Fetch performs a request using any httpi.Doer: *http.Client,
// http.Transport, a wrapper client, or a test double.
func Fetch(d httpi.Doer, url string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(httpi.CacheKey, "fetch:" + url)
	return d.Do(req)
}

func main() {
	resp, err := Fetch(http.DefaultClient, "https://example.com")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
}
```

`*http.Client` satisfies `httpi.Doer` automatically, so no adapter is needed:

```go
var d httpi.Doer = &http.Client{}
```

## API

### `type Doer interface`

```go
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}
```

The interface is a subset of `*http.Client`, implemented by anything with a
matching `Do` method.

### Constants

| Constant     | Value                 | Description                                  |
|--------------|-----------------------|----------------------------------------------|
| `CacheKey`   | `X-Httpi-Cache-Key`   | Header name used to carry a cache key.       |

## License

MIT — see [LICENSE](LICENSE).
