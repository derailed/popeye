// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Popeye

package internal

import (
	"fmt"
	"sync"
	"testing"

	"github.com/derailed/popeye/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestRealizeConcurrentGlossaryAccess(t *testing.T) {
	original := make(Linters, len(Glossary))
	for k, v := range Glossary {
		original[k] = v
	}
	t.Cleanup(func() {
		Glossary = original
	})

	const workers = 8
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func(version string) {
			defer wg.Done()
			a := NewAliases()
			for _, r := range Rs {
				gvr := types.NewGVR(version + "/" + string(r))
				a.metas[gvr] = metav1.APIResource{
					Name:         string(r),
					SingularName: string(r),
				}
			}
			a.Realize()
			for _, r := range Rs {
				if _, ok := a.aliases[string(r)]; !ok {
					t.Errorf("alias %q was not realized", r)
				}
			}
		}(fmt.Sprintf("v%d", i%2+1))
	}
	wg.Wait()
}
