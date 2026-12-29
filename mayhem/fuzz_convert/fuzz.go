// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"k8s.io/apimachinery/pkg/runtime/schema"

	clusterv1beta1 "sigs.k8s.io/cluster-api/api/core/v1beta1"
	"sigs.k8s.io/cluster-api/cmd/clusterctl/client/convert"
)

// Fuzz feeds multi-document YAML to the clusterctl v1beta1 -> v1beta2 converter (`clusterctl alpha convert`).
func Fuzz(data []byte) int {
	c := convert.NewConverter("cluster.x-k8s.io", []schema.GroupVersion{clusterv1beta1.GroupVersion})
	if _, err := c.Convert(data, "v1beta2"); err != nil {
		return -1
	}
	return 0
}
