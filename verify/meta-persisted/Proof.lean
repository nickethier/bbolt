import Contract

theorem proved : Contract := by
  intro h
  by_cases absent : h.f_freelist = 18446744073709551615 <;>
    simp [implementation, absent]
