import Model

def Contract : Prop :=
  ∀ root sequence : BitVec 64,
    implementation { f_root := root, f_sequence := sequence } =
      sequence
