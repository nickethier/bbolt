import Model

def Contract : Prop :=
  ∀ (flags pos ksize vsize : BitVec 32),
    implementation { f_flags := flags, f_pos := pos, f_ksize := ksize, f_vsize := vsize } =
      flags.getLsbD 0
