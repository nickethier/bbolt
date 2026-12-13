import Model

-- Assume a non-nil receiver with exclusive access throughout the call.
def Contract : Prop :=
  ∀ (h : GoRecords.«InBucket»),
    implementation h = { h with f_sequence := h.f_sequence + 1 }
