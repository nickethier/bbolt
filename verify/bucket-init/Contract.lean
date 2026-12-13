import Model

-- The on-file header constructor preserves both inputs independently,
-- including the inline root sentinel (zero) and every sequence bit.
def Contract : Prop :=
  ∀ root seq : BitVec 64,
    (implementation root seq).f_root = root ∧
    (implementation root seq).f_sequence = seq
