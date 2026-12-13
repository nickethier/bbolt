package common

import "testing"

func TestVergoElementFields(t *testing.T) {
	for _, flags := range []uint32{0, 1, 2, 3, 1 << 31, 1<<31 | 1, ^uint32(0)} {
		leaf := leafPageElement{flags: flags, pos: 23, ksize: 42, vsize: 91}
		if leaf.Flags() != flags || leaf.Pos() != 23 || leaf.Ksize() != 42 || leaf.Vsize() != 91 {
			t.Fatalf("leaf projections disagree with %+v", leaf)
		}
		// Only the low bit matters for leaf entries. Page flags require exact equality.
		if leaf.IsBucketEntry() != (flags%2 == 1) {
			t.Errorf("incorrect bucket classification at %#x", flags)
		}
	}
	branch := branchPageElement{pos: 9, ksize: 17, pgid: 1<<63 | 1}
	if branch.Pos() != 9 || branch.Ksize() != 17 || branch.Pgid() != 1<<63|1 {
		t.Fatalf("branch projections disagree with %+v", branch)
	}
}
