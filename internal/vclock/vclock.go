package vclock

type VClock map[string]uint64

func (vc VClock) Increment(nodeId string) {
	vc[nodeId]++
}

func NewVClock() VClock {
	return make(VClock)
}

func (vc VClock) Clone() VClock {
	clone := NewVClock()
	for nodeId, counter := range vc {
		clone[nodeId] = counter
	}
	return clone
}

// Descends reports whether vc is a strict descendant(newer) of other.
//
// That means other happens-before vc: every counter in other is matched or
// exceeded by vc, and vc is strictly newer in at least one place. Equal
// clocks are not descendants of each other, and concurrent clocks return
// false in both directions.
func (vc VClock) Descends(other VClock) bool {
	strictlyNewer := false

	for node, otherCounter := range other {
		counter := vc[node]
		// other descends vc
		if counter < otherCounter {
			return false
		}
		// vc descends other
		if counter > otherCounter {
			strictlyNewer = true
		}
	}

	// A node present only in vc counts as 0 in other, so any positive
	// counter there also makes vc strictly newer.
	for node, counter := range vc {
		if _, ok := other[node]; !ok && counter > 0 {
			strictlyNewer = true
		}
	}

	return strictlyNewer
}

// Conflicts arise because the system prioritize write availability over absolute consistency.
// Multiple concurrent versions of an objet are created in process.
// Two forms of Reconciliation to resolve the conflicts.
//
// Syntactic ( versions, clocks ): System driven
//  Which Version survive?
//	newer version subsume and descends older version, older becomes obsolete and  discarded.
//  for concurrent clocks: {A:2, B:1} & {A:1, B:2}, both versions are preserved.
//	dynamo itself does this.
//
// Semantic ( values ): Application-driven
//	What should the final value be ?
//	independent write branches from common ancestor. Dynamo is unable to tell which one is right.
//	It returns all conflicting leaf versions along with their VClock on read operation.
//
//	app layer merges the values and writes back a unified version with combined context.

// Keeping the highest verison of each node, represents the recent update.
func (vc VClock) Merge(other VClock) VClock {
	reconciled := vc.Clone()

	for nodeId, version := range other {
		if reconciled[nodeId] < version {
			reconciled[nodeId] = version
		}
	}

	return reconciled
}
