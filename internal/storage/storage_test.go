package storage

import (
	"testing"

	"github.com/yadneshx17/grove-db/internal/types"
	"github.com/yadneshx17/grove-db/internal/vclock"
)

func TestGetMissingKey(t *testing.T) {
	st := NewStorage()

	got, ok := st.Get("missing")
	if ok {
		t.Fatalf("Get(missing) ok = true, want false")
	}
	if got != nil {
		t.Fatalf("Get(missing) = %v, want nil", got)
	}
}

func TestPutAndGet(t *testing.T) {
	st := NewStorage()

	v := types.Version{
		Value: "hello",
		Clock: vclock.VClock{"n1": 1},
	}
	st.Put("k1", v)

	got, ok := st.Get("k1")
	if !ok {
		t.Fatalf("Get(k1) ok = false, want true")
	}
	if len(got) != 1 {
		t.Fatalf("len(Get(k1)) = %d, want 1", len(got))
	}
	if got[0].Value != "hello" {
		t.Fatalf("Get(k1)[0].Value = %q, want %q", got[0].Value, "hello")
	}
}

// Newer incoming version descends existing; the old version is discarded.
func TestPutNewerVersionReplacesOlder(t *testing.T) {
	st := NewStorage()
	key := types.Key("k1")

	st.Put(key, types.Version{Value: "v1", Clock: vclock.VClock{"n1": 1}})
	st.Put(key, types.Version{Value: "v2", Clock: vclock.VClock{"n1": 2}})

	got, ok := st.Get(key)
	if !ok {
		t.Fatalf("Get(k1) ok = false, want true")
	}
	if len(got) != 1 {
		t.Fatalf("len(Get(k1)) = %d, want 1", len(got))
	}
	if got[0].Value != "v2" {
		t.Fatalf("Get(k1)[0].Value = %q, want %q", got[0].Value, "v2")
	}
}

// Stale incoming version (existing descends it) is ignored, e.g. a delayed message.
func TestPutOlderVersionIsIgnored(t *testing.T) {
	st := NewStorage()
	key := types.Key("k1")

	st.Put(key, types.Version{Value: "v2", Clock: vclock.VClock{"n1": 2}})
	st.Put(key, types.Version{Value: "v1", Clock: vclock.VClock{"n1": 1}})

	got, _ := st.Get(key)
	if len(got) != 1 {
		t.Fatalf("len(Get(k1)) = %d, want 1", len(got))
	}
	if got[0].Value != "v2" {
		t.Fatalf("Get(k1)[0].Value = %q, want %q", got[0].Value, "v2")
	}
}

// concurrent clocks keep both version
func TestPutConcurrentVersionsKeepSiblings(t *testing.T) {
	st := NewStorage()
	key := types.Key("k1")

	st.Put(key, types.Version{Value: "v1", Clock: vclock.VClock{"n1": 1}})
	st.Put(key, types.Version{Value: "v2", Clock: vclock.VClock{"n2": 1}})

	got, _ := st.Get(key)
	if len(got) != 2 {
		t.Fatalf("len(Get(k1)) = %d, want 2 (siblings)", len(got))
	}

	// Order is not guaranteed to matter here; just check both values exist.
	values := map[string]bool{}
	for _, v := range got {
		values[v.Value] = true
	}
	if !values["v1"] || !values["v2"] {
		t.Fatalf("Get(k1) values = %v, want both v1 and v2", values)
	}
}

func TestGetReturnsCopy(t *testing.T) {
	st := NewStorage()
	key := types.Key("k1")

	st.Put(key, types.Version{Value: "v1", Clock: vclock.VClock{"n1": 1}})

	got, _ := st.Get(key)
	got[0].Value = "mutated"

	got2, _ := st.Get(key)
	if got2[0].Value != "v1" {
		t.Fatalf("stored value changed after mutating Get result: got %q, want %q", got2[0].Value, "v1")
	}
}

func TestPutEqualVersionIsNotDuplicated(t *testing.T) {
	st := NewStorage()
	key := types.Key("k1")
	v := types.Version{Value: "v1", Clock: vclock.VClock{"n1": 1}}

	st.Put(key, v)
	st.Put(key, v)

	got, _ := st.Get(key)
	if len(got) != 1 {
		t.Fatalf("len(Get(k1)) = %d, want 1 (no duplicate)", len(got))
	}
	if got[0].Value != "v1" {
		t.Fatalf("Get(k1)[0].Value = %q, want %q", got[0].Value, "v1")
	}
}
