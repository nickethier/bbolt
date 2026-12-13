import Contract

theorem proved : Contract := by
  intro xs i j
  split
  next h =>
    have hi : 0 ≤ i ∧ i < xs.length := by omega
    have hj : 0 ≤ j ∧ j < xs.length := by omega
    simp only [implementation, List.length_set, if_pos hi, if_pos hj]
    refine ⟨_, rfl, by simp, ?_⟩
    intro k
    by_cases a : k = i.toNat
    · subst k
      by_cases b : i.toNat = j.toNat
      · simp [b, show j.toNat < xs.length by omega]
      · simp [Ne.symm b, show i.toNat < xs.length by omega, show j.toNat < xs.length by omega]
    · by_cases b : k = j.toNat
      · subst k
        simp [a, show j.toNat < xs.length by omega, show i.toNat < xs.length by omega]
      · simp [a, b, Ne.symm a, Ne.symm b]
  next h =>
    simp only [implementation, List.length_set]
    split <;> first | rfl | (split <;> first | rfl | omega)
