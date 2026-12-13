import Model

def Contract : Prop :=
  ∀ (pos ksize : BitVec 32) (pgid : BitVec 64),
    implementation { f_pos := pos, f_ksize := ksize, f_pgid := pgid } =
      ksize
