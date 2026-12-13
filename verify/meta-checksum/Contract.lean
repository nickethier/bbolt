import Model

-- Assume stable contents of the non-nil receiver throughout the call.
def Contract : Prop :=
  ∀ (h : GoRecords.Meta),
    implementation h = h.f_checksum
