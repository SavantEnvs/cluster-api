// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"sigs.k8s.io/cluster-api/bootstrap/kubeadm/pkg/types"
)

// Fuzz decodes kubeadm v1beta2-v1beta4 YAML as each of the three configuration kinds.
func Fuzz(data []byte) int {
	s := string(data)
	_, _, e1 := types.UnmarshalClusterConfiguration(s)
	_, e2 := types.UnmarshalInitConfiguration(s)
	_, e3 := types.UnmarshalJoinConfiguration(s)
	if e1 != nil && e2 != nil && e3 != nil {
		return -1
	}
	return 0
}
