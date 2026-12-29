// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Popeye

package internal

import (
	"testing"

	"github.com/derailed/popeye/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func TestAliasesMetaLookupNormalizedGVRKeys(t *testing.T) {
	pod := metav1.APIResource{Name: "pods", SingularName: "pod", Kind: "Pod", Namespaced: true}
	node := metav1.APIResource{Name: "nodes", SingularName: "node", Kind: "Node", Namespaced: false}
	v1 := schema.GroupVersion{Version: "v1"}

	a := NewAliases()
	a.addMeta(types.NewGVRFromAPIRes(v1, pod), pod)
	a.addMeta(types.NewGVRFromAPIRes(v1, node), node)

	if !a.IsNamespaced(types.NewGVR("v1/pods")) {
		t.Error("expected pods to be namespaced")
	}
	if a.IsNamespaced(types.NewGVR("v1/nodes")) {
		t.Error("expected nodes to be cluster-scoped")
	}
	if got := a.Singular(types.NewGVR("v1/pods")); got != "pod" {
		t.Errorf("Singular(v1/pods) = %q, want %q", got, "pod")
	}

	a.aliases["node"] = types.NewGVRFromAPIRes(v1, node)
	if got := a.TitleFor("node", true); got != "nodes" {
		t.Errorf("TitleFor(node, true) = %q, want %q", got, "nodes")
	}

	// Lookups constructed from discovery metadata must also match normalized keys.
	b := NewAliases()
	b.addMeta(types.NewGVR("v1/nodes"), node)
	if b.IsNamespaced(types.NewGVRFromAPIRes(v1, node)) {
		t.Error("expected nodes to be cluster-scoped when looked up by API resource GVR")
	}
	if got := b.Singular(types.NewGVRFromAPIRes(v1, node)); got != "node" {
		t.Errorf("Singular(apiRes nodes) = %q, want %q", got, "node")
	}
}
