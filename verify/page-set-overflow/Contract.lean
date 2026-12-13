import Model

-- Assume a non-nil receiver with exclusive access throughout the call.
def Contract : Prop :=
  ∀ (h : GoRecords.«Page») (v : BitVec 32),
    implementation h v = { h with f_overflow := v }
