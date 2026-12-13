import Contract

theorem proved : Contract := by
  intro xs i j
  unfold implementation
  split <;> split <;> try split
  all_goals first | rfl | omega | contradiction
