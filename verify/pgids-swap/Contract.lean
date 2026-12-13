import Model

-- The observations refer to the original input, including when i = j.
def Contract : Prop :=
  ∀ (xs : List Nat) (i j : Int),
    if 0 ≤ i ∧ i < xs.length ∧ 0 ≤ j ∧ j < xs.length then
      ∃ ys, implementation xs i j = some ys ∧ ys.length = xs.length ∧
        ∀ k : Nat, ys[k]? =
          if k = i.toNat then xs[j.toNat]? else
          if k = j.toNat then xs[i.toNat]? else xs[k]?
    else implementation xs i j = none
