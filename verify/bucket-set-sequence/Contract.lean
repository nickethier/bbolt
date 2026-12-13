import Model

-- Assume a non-nil receiver with exclusive access throughout the call.
def Contract : Prop :=
  ∀ (h : GoRecords.«InBucket») (v : BitVec 64),
    implementation h v = { h with f_sequence := v }
