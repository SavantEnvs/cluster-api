// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"bytes"

	bootstrapv1 "sigs.k8s.io/cluster-api/api/bootstrap/kubeadm/v1beta2"
	"sigs.k8s.io/cluster-api/bootstrap/kubeadm/pkg/cloudinit"
	"sigs.k8s.io/cluster-api/bootstrap/kubeadm/pkg/ignition"
)

// Fuzz splits the input on NUL into fields and renders a worker-node cloud-init user data and an Ignition config
// from them: field 0 is the join configuration, 1 a pre-kubeadm command, 2 a post-kubeadm command, 3 a boot
// command, 4/5 the path and content of a user file. All six fields are required (precondition of the renderer's
// caller, which always has a join configuration; the rest may be empty).
func Fuzz(data []byte) int {
	f := bytes.Split(data, []byte{0})
	if len(f) != 6 {
		return -1
	}
	base := func() cloudinit.BaseUserData {
		return cloudinit.BaseUserData{
			PreKubeadmCommands:  []string{string(f[1])},
			PostKubeadmCommands: []string{string(f[2])},
			BootCommands:        []string{string(f[3])},
			WriteFiles:          []bootstrapv1.File{{Path: string(f[4]), Content: string(f[5]), Owner: "root:root", Permissions: "0644"}},
		}
	}
	ci, ciErr := cloudinit.NewNode(&cloudinit.NodeInput{BaseUserData: base(), JoinConfiguration: string(f[0])})
	_ = ci
	_, _, igErr := ignition.NewNode(&ignition.NodeInput{
		NodeInput: &cloudinit.NodeInput{BaseUserData: base(), JoinConfiguration: string(f[0])},
	})
	if ciErr != nil && igErr != nil {
		return -1
	}
	return 0
}
