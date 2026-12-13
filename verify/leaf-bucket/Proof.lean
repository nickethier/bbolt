import Contract

theorem proved : Contract := by
  intro flags pos ksize vsize
  change decide (flags &&& 1#32 ≠ 0) = flags.getLsbD 0
  rw [BitVec.and_one_eq_setWidth_ofBool_getLsbD]
  cases flags.getLsbD 0 <;> decide
