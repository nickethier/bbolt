import Model

-- The on-file format assigns these four literal flags to page types.
def Contract : Prop :=
  ∀ (id : BitVec 64) (flags count : BitVec 16) (overflow : BitVec 32),
    implementation { f_id := id, f_flags := flags, f_count := count, f_overflow := overflow } =
      decide (flags = 0x01 ∨ flags = 0x02 ∨ flags = 0x04 ∨ flags = 0x10)
