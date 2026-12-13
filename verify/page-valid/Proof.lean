import Contract

theorem proved : Contract := by
  intro id flags count overflow
  simp only [implementation, Callee0.implementation, Callee1.implementation, Callee2.implementation]
  all_goals (try simp only [Callee3.implementation])
  all_goals
    by_cases isBranch : flags = 0x01 <;>
    by_cases isLeaf : flags = 0x02 <;>
    by_cases isMeta : flags = 0x04 <;>
    by_cases isFreelist : flags = 0x10 <;>
    simp_all
