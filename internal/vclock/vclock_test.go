package vclock

import (
	"fmt"
	"reflect"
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
			// t.Logf("vc = %v", vc)
			if got := vc[tc.nodeID]; got != tc.exp {
				t.Errorf("Increment(%q) = %d, want %d", tc.nodeID, got, tc.exp)
			}
		})
	}
}

func TestClone(t *testing.T) {
	orig := NewVClock()
	orig["n1"] = 2
	orig["n2"] = 1

	clone := orig.Clone()

	// Cases :)
	// 1. Same contents
	if !reflect.DeepEqual(clone, orig) {
		t.Fatalf("Clone() = %v, want %v", clone, orig)
	}

	// 2. Mutating the clone must not touch the original
	// catches: clone := vc, both point at the same map
	clone.Increment("n1")
	if orig["n1"] != 2 {
		t.Errorf("mutating clone changed original: orig[n1] = %d, want 2", orig["n1"])
	}
	if clone["n1"] != 3 {
		t.Errorf("clone[n1] = %d, want 3", clone["n1"])
	}

	// 3. Mutating the original must not touch the clone
	orig.Increment("n2")
	if clone["n2"] != 1 {
		t.Errorf("mutating original changed clone: clone[n2] = %d, want 1", clone["n2"])
	}

	// 4. Cloning an empty clock yields an empty, usable clock (not nil)
	empty := NewVClock().Clone()
	if empty == nil {
		t.Fatal("Clone() of empty clock = nil, want non-nil")
	}
	if len(empty) != 0 {
		t.Errorf("len(Clone() of empty) = %d, want 0", len(empty))
	}
}

func TestDescends(t *testing.T) {
	cases := []struct {
		name  string
		vc    VClock
		other VClock
		want  bool
	}{
		{"empty vs empty", VClock{}, VClock{}, false},
		{"non-empty vs empty", VClock{"n1": 1}, VClock{}, true},
		{"empty vs non-empty", VClock{}, VClock{"n1": 1}, false},

		{"newer counter", VClock{"n1": 2}, VClock{"n1": 1}, true},
		{"older counter", VClock{"n1": 1}, VClock{"n1": 2}, false},

		// Equal
		{"equal clocks", VClock{"n1": 1}, VClock{"n1": 1}, false},

		{"extra node in vc", VClock{"n1": 1, "n2": 1}, VClock{"n1": 1}, true},
		{"missing node in vc", VClock{"n1": 1}, VClock{"n1": 1, "n2": 1}, false},
		{"dominates everywhere", VClock{"n1": 2, "n2": 2}, VClock{"n1": 1, "n2": 1}, true},

		// Counter decrease: newer clock hasnt accounted for the older clocks history
		{"concurrent: one counter decrease", VClock{"n1": 2, "n2": 1}, VClock{"n1": 1, "n2": 3}, false},

		// Zero counter
		{"extra node with zero counter", VClock{"n1": 1, "n2": 0}, VClock{"n1": 1}, false},

		// Concurrent clocks descend from neither side.
		{"concurrent: vc side", VClock{"n1": 2, "n2": 1}, VClock{"n1": 1, "n2": 2}, false},

		{"concurrent: other side", VClock{"n1": 1, "n2": 2}, VClock{"n1": 2, "n2": 1}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.vc.Descends(tc.other); got != tc.want {
				t.Errorf("%v.Descends(%v) = %v, want %v", tc.vc, tc.other, got, tc.want)
			}
		})
	}
}

func TestMerge(t *testing.T) {
	cases := []struct {
		name     string
		vc       VClock
		other    VClock
		expected VClock
	}{
		{
			name:     "concurrent siblings",
			vc:       VClock{"n1": 2, "n2": 1},
			other:    VClock{"n1": 1, "n2": 2},
			expected: VClock{"n1": 2, "n2": 2},
		},
		{
			name:     "vc dominates other",
			vc:       VClock{"n1": 2, "n2": 1},
			other:    VClock{"n1": 1, "n2": 1},
			expected: VClock{"n1": 2, "n2": 1},
		},
		{
			name:     "other dominates vc",
			vc:       VClock{"n1": 1, "n2": 1},
			other:    VClock{"n1": 2, "n2": 1},
			expected: VClock{"n1": 2, "n2": 1},
		},
		{
			name:     "equal clocks",
			vc:       VClock{"n1": 1, "n2": 2},
			other:    VClock{"n1": 1, "n2": 2},
			expected: VClock{"n1": 1, "n2": 2},
		},
		{
			name:     "disjoint nodes",
			vc:       VClock{"n1": 1},
			other:    VClock{"n2": 2},
			expected: VClock{"n1": 1, "n2": 2},
		},
		{
			name:     "merge with empty other",
			vc:       VClock{"n1": 1, "n2": 3},
			other:    VClock{},
			expected: VClock{"n1": 1, "n2": 3},
		},
		{
			name:     "merge with empty vc",
			vc:       VClock{},
			other:    VClock{"n1": 1, "n2": 3},
			expected: VClock{"n1": 1, "n2": 3},
		},
		{
			name:     "both empty",
			vc:       VClock{},
			other:    VClock{},
			expected: VClock{},
		},
		{
			name:     "multi-node mixed",
			vc:       VClock{"n1": 3, "n2": 1, "n3": 4},
			other:    VClock{"n1": 2, "n2": 5, "n4": 1},
			expected: VClock{"n1": 3, "n2": 5, "n3": 4, "n4": 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.vc.Merge(tc.other); !reflect.DeepEqual(got, tc.expected) {
				t.Errorf("Merge(%v, %v) = %v, want %v", tc.vc, tc.other, got, tc.expected)
			}
		})
	}
}

// EXTRA tests these are already satified if abocve works.
func TestMergeDoesNotMutateInputs(t *testing.T) {
	vc := VClock{"n1": 2, "n2": 1}
	other := VClock{"n1": 1, "n2": 3, "n3": 1}

	vcBefore := vc.Clone()
	otherBefore := other.Clone()

	merged := vc.Merge(other)

	if !reflect.DeepEqual(vc, vcBefore) {
		t.Errorf("Merge mutated vc: got %v, want %v", vc, vcBefore)
	}
	if !reflect.DeepEqual(other, otherBefore) {
		t.Errorf("Merge mutated other: got %v, want %v", other, otherBefore)
	}

	// Mutating the result must not affect inputs either.
	merged.Increment("n1")
	if !reflect.DeepEqual(vc, vcBefore) {
		t.Errorf("mutating merged changed vc: got %v, want %v", vc, vcBefore)
	}
	if !reflect.DeepEqual(other, otherBefore) {
		t.Errorf("mutating merged changed other: got %v, want %v", other, otherBefore)
	}
}

func TestMergeDominatesConcurrentSiblings(t *testing.T) {
	a := VClock{"n1": 2, "n2": 1}
	b := VClock{"n1": 1, "n2": 2}

	merged := a.Merge(b)

	// The merged clock must dominate both siblings so the reconciled write
	// can replace them without losing causal history.
	if !merged.Descends(a) {
		t.Errorf("merged %v should descend from a %v", merged, a)
	}
	if !merged.Descends(b) {
		t.Errorf("merged %v should descend from b %v", merged, b)
	}
}
