// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Popeye

package internal

import "testing"

func TestGreaterV(t *testing.T) {
	cases := []struct {
		v1, v2 string
		want   bool
	}{
		{"", "", true},
		{"", "v1", false},
		{"v1", "", true},
		{"v1", "v1", false},
		{"v1", "v2", false},
		{"v2", "v1", true},
		{"v3", "v2", true},
		{"v2", "v3", false},
		{"v1beta2", "v1beta1", true},
		{"v1beta1", "v1beta2", false},
	}

	for _, tc := range cases {
		if got := greaterV(tc.v1, tc.v2); got != tc.want {
			t.Errorf("greaterV(%q, %q) = %v, want %v", tc.v1, tc.v2, got, tc.want)
		}
	}
}
