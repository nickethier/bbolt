import Model

-- IDs are unsigned. This also covers ties and self-comparisons.
def Contract : Prop :=
  ∀ (xs : List Nat) (i j : Int), implementation xs i j =
    if 0 ≤ i ∧ i < xs.length ∧ 0 ≤ j ∧ j < xs.length then
      some (decide (xs[i.toNat]?.getD 0 < xs[j.toNat]?.getD 0))
    else none
