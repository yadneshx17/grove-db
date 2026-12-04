package vclock

import (
	"fmt"
	"testing"
)

func TestIncrement(t *testing.T) {
	vc := NewVClock()

	cases := []struct {
		nodeID string
		exp    uint64
	}{
		{"n1", 1},
		{"n1", 2}, // second increment on the same node
		{"n2", 1},
		{"n3", 1},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%s-%d", tc.nodeID, i), func(t *testing.T) {
			vc.Increment(tc.nodeID)
			t.Logf("vc = %v", vc)
			if got := vc[tc.nodeID]; got != tc.exp {
				t.Errorf("Increment(%q) = %d, want %d", tc.nodeID, got, tc.exp)
			}
		})
	}
}
