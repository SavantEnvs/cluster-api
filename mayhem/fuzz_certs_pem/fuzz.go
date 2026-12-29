// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"sigs.k8s.io/cluster-api/util/certs"
)

// Fuzz decodes PEM certificates and private keys as stored in cluster secrets.
func Fuzz(data []byte) int {
	_, e1 := certs.DecodeCertPEM(data)
	_, e2 := certs.DecodePrivateKeyPEM(data)
	if e1 != nil && e2 != nil {
		return -1
	}
	return 0
}
