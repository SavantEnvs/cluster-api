// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"bytes"

	"sigs.k8s.io/cluster-api/util/container"
)

// Fuzz splits the input at the first NUL into (image, repository). Without a NUL there is no pair: reject.
func Fuzz(data []byte) int {
	i := bytes.IndexByte(data, 0)
	if i < 0 {
		return -1
	}
	_, _ = container.ModifyImageRepository(string(data[:i]), string(data[i+1:]))
	_ = container.ValidateImageRepository(string(data[i+1:]))
	return 0
}
