// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"bytes"
	"time"

	corev1 "k8s.io/api/core/v1"

	"sigs.k8s.io/cluster-api/util/kubeconfig"
	"sigs.k8s.io/cluster-api/util/secret"
)

// Fuzz splits the input at the first NUL: the head is a kubeconfig stored in a cluster Secret (parsed with
// clientcmd and its client certificates decoded), the tail is a Secret name for ParseSecretName.
func Fuzz(data []byte) int {
	cfg, name, _ := bytes.Cut(data, []byte{0})
	_, _, _ = secret.ParseSecretName(string(name))
	s := &corev1.Secret{Data: map[string][]byte{secret.KubeconfigDataName: cfg}}
	if _, err := kubeconfig.NeedsClientCertRotation(s, time.Hour); err != nil {
		return -1
	}
	return 0
}
