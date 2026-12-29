// Known-answer probe for mayhem/test.sh. Linked dynamically (cgo) so the sabotage shim can neuter it;
// build.sh asserts it is dynamically linked. Prints one `name=value` line per probe.
package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"fmt"

	"sigs.k8s.io/cluster-api/bootstrap/kubeadm/pkg/types"
	"sigs.k8s.io/cluster-api/cmd/clusterctl/client/yamlprocessor"
	"sigs.k8s.io/cluster-api/util/container"
	"sigs.k8s.io/cluster-api/util/version"
	utilyaml "sigs.k8s.io/cluster-api/util/yaml"
)

func main() {
	r, err := container.ModifyImageRepository("registry.k8s.io/coredns/coredns:v1.11.1", "example.com/mirror")
	fmt.Printf("image_repo=%s err=%v\n", r, err)
	t, err := container.ModifyImageTag("registry.k8s.io/coredns/coredns:v1.11.1", "v9.9.9")
	fmt.Printf("image_tag=%s err=%v\n", t, err)
	fmt.Printf("oci_tag=%s\n", container.SemverToOCIImageTag("v1.2.3+build.5"))
	v, err := version.ParseTolerantImageTag("v1.28.3_foo")
	fmt.Printf("tolerant=%s err=%v\n", v, err)

	p := yamlprocessor.NewSimpleProcessor()
	vars, err := p.GetVariables([]byte("a: ${FOO}\nb: ${BAR:=baz}\n"))
	fmt.Printf("vars=%v err=%v\n", vars, err)
	out, err := p.Process([]byte("a: ${FOO}\nb: ${BAR:=baz}\n"), func(s string) (string, error) {
		if s == "FOO" {
			return "hello", nil
		}
		return "", nil
	})
	fmt.Printf("process=%q err=%v\n", out, err)

	objs, err := utilyaml.ToUnstructured([]byte("apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: a\n---\napiVersion: v1\nkind: Secret\nmetadata:\n  name: b\n"))
	n := ""
	for _, o := range objs {
		n += o.GetKind() + "/" + o.GetName() + ";"
	}
	fmt.Printf("objs=%d %s err=%v\n", len(objs), n, err)

	cc, _, err := types.UnmarshalClusterConfiguration("apiVersion: kubeadm.k8s.io/v1beta4\nkind: ClusterConfiguration\ncontrolPlaneEndpoint: cp.example.com:6443\ncertificatesDir: /etc/k\n")
	if err == nil {
		fmt.Printf("kubeadm=%s/%s\n", cc.ControlPlaneEndpoint, cc.CertificatesDir)
	} else {
		fmt.Printf("kubeadm err=%v\n", err)
	}
}
