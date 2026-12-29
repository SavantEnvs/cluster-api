// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"sigs.k8s.io/cluster-api/util/container"
	"sigs.k8s.io/cluster-api/util/version"
)

// Fuzz parses a tolerant image-tag version and converts semver to an OCI tag.
func Fuzz(data []byte) int {
	s := string(data)
	_ = container.SemverToOCIImageTag(s)
	if _, err := version.ParseTolerantImageTag(s); err != nil {
		return -1
	}
	return 0
}
