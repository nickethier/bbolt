import Model

-- Assume exclusive access to the non-nil receiver throughout the call.
def Contract : Prop :=
  ∀ (h : GoRecords.Meta) (v : BitVec 32),
    implementation h v = { h with f_pageSize := v }
