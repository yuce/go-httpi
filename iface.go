package httpi

import (
	"net/http"
)

const (
	CacheKey = "X-Httpi-Cache-Key"
)

type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}
