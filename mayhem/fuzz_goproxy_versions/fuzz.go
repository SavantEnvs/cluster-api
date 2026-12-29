// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"

	"sigs.k8s.io/cluster-api/internal/goproxy"
)

// body is the response served as the module version list. It is stored atomically and replaced for every input.
var body atomic.Pointer[[]byte]

var host, scheme = func() (string, string) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The client walks major versions (…/v2/@v/list, …) until it gets 404, so only serve the v1 list.
		if !strings.Contains(r.URL.Path, "/v2/") {
			if b := body.Load(); b != nil {
				_, _ = w.Write(*b)
				return
			}
		}
		http.NotFound(w, r)
	}))
	s, h, _ := goproxy.GetSchemeAndHost(srv.URL)
	return h, s
}()

// Fuzz serves the input as a GOPROXY "@v/list" response from a local httptest server and parses it with
// goproxy.Client.GetVersions (the clusterctl version-list reader).
func Fuzz(data []byte) int {
	b := append([]byte(nil), data...)
	body.Store(&b)
	if _, err := goproxy.NewClient(scheme, host).GetVersions(context.Background(), "example.com/mod"); err != nil {
		return -1
	}
	return 0
}
