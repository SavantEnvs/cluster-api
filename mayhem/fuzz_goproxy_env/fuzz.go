// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"sigs.k8s.io/cluster-api/internal/goproxy"
)

// Fuzz parses a GOPROXY environment value as clusterctl does to pick the version-list endpoint.
func Fuzz(data []byte) int {
	if _, _, err := goproxy.GetSchemeAndHost(string(data)); err != nil {
		return -1
	}
	return 0
}
