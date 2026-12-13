import Model

-- Assume exclusive access to the non-nil receiver throughout the call.
def Contract : Prop :=
  ∀ (h : GoRecords.Meta),
    implementation h = { h with f_txid := h.f_txid + 1 }
