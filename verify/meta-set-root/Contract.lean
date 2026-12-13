import Model

-- Assume exclusive access to the non-nil receiver throughout the call.
def Contract : Prop :=
  ∀ (h : GoRecords.Meta) (v : GoRecords.InBucket),
    implementation h v = { h with f_root := v }
