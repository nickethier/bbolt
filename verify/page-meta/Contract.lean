import Model

def Contract : Prop :=
  ∀ (id : BitVec 64) (flags count : BitVec 16) (overflow : BitVec 32),
    implementation { f_id := id, f_flags := flags, f_count := count, f_overflow := overflow } =
      decide (flags = 0x04)
