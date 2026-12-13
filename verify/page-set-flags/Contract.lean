import Model

-- Assume a non-nil receiver with exclusive access throughout the call.
def Contract : Prop :=
  ∀ (h : GoRecords.«Page») (v : BitVec 16),
    implementation h v = { h with f_flags := v }
