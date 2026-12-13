package common

import "testing"

func TestVergoSequenceUpdate(t *testing.T) {
	for _, root := range []Pgid{7, 0, ^Pgid(0)} {
		for _, seq := range []uint64{0, 1, 1 << 63, ^uint64(0) - 1, ^uint64(0)} {
			h := InBucket{root: root, sequence: seq}
			h.IncSequence()
			if h != (InBucket{root: root, sequence: seq + 1}) {
				t.Fatalf("increment (%d,%d) produced %+v", root, seq, h)
			}
			h.SetRootPage(root + 1)
			if h != (InBucket{root: root + 1, sequence: seq + 1}) {
				t.Fatalf("root update produced %+v", h)
			}
			h.SetInSequence(seq)
			if h != (InBucket{root: root + 1, sequence: seq}) {
				t.Fatalf("sequence update produced %+v", h)
			}
		}
	}
}

func TestVergoPageUpdates(t *testing.T) {
	for i := 0; i < 1<<16; i++ {
		f := uint16(i)
		p := Page{id: 7, flags: 1, count: 9, overflow: 11}
		p.SetFlags(f)
		valid := f == 1 || f == 2 || f == 4 || f == 16
		if p != (Page{id: 7, flags: f, count: 9, overflow: 11}) || p.IsValidPage() != valid {
			t.Fatalf("flag %#x produced %+v", f, p)
		}
		p.SetCount(^f)
		if p != (Page{id: 7, flags: f, count: ^f, overflow: 11}) || p.IsValidPage() != valid {
			t.Fatalf("count update changed state for %#x: %+v", f, p)
		}
		p.SetId(^Pgid(0))
		if p != (Page{id: ^Pgid(0), flags: f, count: ^f, overflow: 11}) {
			t.Fatalf("id update produced %+v", p)
		}
		p.SetOverflow(0)
		if p != (Page{id: ^Pgid(0), flags: f, count: ^f}) {
			t.Fatalf("overflow update produced %+v", p)
		}
	}
}

func TestVergoElementUpdates(t *testing.T) {
	for _, v := range []uint32{0, 1, 3, 1 << 31, ^uint32(0)} {
		b := branchPageElement{pos: 5, ksize: 7, pgid: 9}
		b.SetPos(v)
		if b != (branchPageElement{pos: v, ksize: 7, pgid: 9}) {
			t.Fatal(b)
		}
		b.SetKsize(^v)
		if b != (branchPageElement{pos: v, ksize: ^v, pgid: 9}) {
			t.Fatal(b)
		}
		b.SetPgid(1 << 63)
		if b != (branchPageElement{pos: v, ksize: ^v, pgid: 1 << 63}) {
			t.Fatal(b)
		}
		l := leafPageElement{flags: 3, pos: 5, ksize: 7, vsize: 9}
		l.SetFlags(v)
		if l != (leafPageElement{flags: v, pos: 5, ksize: 7, vsize: 9}) || l.IsBucketEntry() != (v&1 != 0) {
			t.Fatal(l)
		}
		l.SetPos(^v)
		if l != (leafPageElement{flags: v, pos: ^v, ksize: 7, vsize: 9}) {
			t.Fatal(l)
		}
		l.SetKsize(v + 1)
		if l != (leafPageElement{flags: v, pos: ^v, ksize: v + 1, vsize: 9}) {
			t.Fatal(l)
		}
		l.SetVsize(v - 1)
		if l != (leafPageElement{flags: v, pos: ^v, ksize: v + 1, vsize: v - 1}) {
			t.Fatal(l)
		}
	}
}
