package common

import (
	"fmt"
	"testing"
)

func TestVergoBucketHeader(t *testing.T) {
	for _, root := range []Pgid{0, 3, ^Pgid(0)} {
		for _, seq := range []uint64{0, 1, 1 << 63, ^uint64(0)} {
			got := NewInBucket(root, seq)
			want := InBucket{root: root, sequence: seq}
			if got != want {
				t.Errorf("NewInBucket(%#x, %#x) = %+v, want %+v", root, seq, got, want)
			}
			if want.RootPage() != root || want.InSequence() != seq {
				t.Errorf("header %+v: got root=%#x sequence=%#x", want, want.RootPage(), want.InSequence())
			}
		}
	}
}

func TestVergoPageFlags(t *testing.T) {
	for value := 0; value < 1<<16; value++ {
		flags := uint16(value)
		p := Page{id: 3, flags: flags}
		// On-file literals make the oracle independent of the production constants.
		for _, check := range []struct {
			name string
			got  bool
			want bool
		}{
			{"IsBranchPage", p.IsBranchPage(), flags == 0x01},
			{"IsLeafPage", p.IsLeafPage(), flags == 0x02},
			{"IsMetaPage", p.IsMetaPage(), flags == 0x04},
			{"IsFreelistPage", p.IsFreelistPage(), flags == 0x10},
			{"IsValidPage", p.IsValidPage(), flags == 0x01 || flags == 0x02 || flags == 0x04 || flags == 0x10},
		} {
			if check.got != check.want {
				t.Fatalf("%s at flag %#04x = %t, want %t", check.name, flags, check.got, check.want)
			}
		}
	}
}

func TestVergoPageFlagWitnesses(t *testing.T) {
	for _, test := range []struct {
		flags uint16
		valid bool
	}{
		{0x0000, false},
		{0x0001, true},
		{0x0002, true},
		{0x0003, false},
		{0x0004, true},
		{0x0008, false},
		{0x0010, true},
		{0x0011, false},
		{0x8000, false},
		{0xffff, false},
	} {
		t.Run(fmt.Sprintf("%#04x", test.flags), func(t *testing.T) {
			p := Page{id: ^Pgid(0), flags: test.flags, count: 0x8000, overflow: ^uint32(0)}
			if got := p.IsValidPage(); got != test.valid {
				t.Errorf("IsValidPage at flag %#04x = %t, want %t", test.flags, got, test.valid)
			}
		})
	}
}

func TestVergoPageHeader(t *testing.T) {
	for _, p := range []Page{
		{},
		{id: 1 << 63, flags: 0x7fff, count: 0xffff, overflow: 1},
		{id: 3, flags: 0x8000, count: 1, overflow: ^uint32(0)},
		{id: ^Pgid(0), flags: 0xffff, count: 0x8000, overflow: 1 << 31},
	} {
		if p.Id() != p.id || p.Flags() != p.flags || p.Count() != p.count || p.Overflow() != p.overflow {
			t.Errorf("header %+v: got id=%#x flags=%#x count=%#x overflow=%#x",
				p, p.Id(), p.Flags(), p.Count(), p.Overflow())
		}
	}
}
