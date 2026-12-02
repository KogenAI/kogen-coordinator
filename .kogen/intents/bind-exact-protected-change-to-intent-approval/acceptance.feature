Feature: Bind an exact replacement to the ordinary Intent approval
  Scenario: Prepare the lossless card input without editing the protected file
    Then bind-exact-protected-change-to-intent-approval: the card returns the proposed path and exact before and after bytes from the original checkout

  Scenario: Refuse ambiguous or stale card input - duplicate path
    Then bind-exact-protected-change-to-intent-approval: card preparation refuses "duplicate path"

  Scenario: Refuse ambiguous or stale card input - dot path
    Then bind-exact-protected-change-to-intent-approval: card preparation refuses "dot path"

  Scenario: Refuse ambiguous or stale card input - symlink alias
    Then bind-exact-protected-change-to-intent-approval: card preparation refuses "symlink alias"

  Scenario: Refuse ambiguous or stale card input - wrong before
    Then bind-exact-protected-change-to-intent-approval: card preparation refuses "wrong before"

  Scenario: Check a candidate against one persisted approval - exact project.yaml
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "accepts" for "exact project.yaml"

  Scenario: Check a candidate against one persisted approval - changed HEAD
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "changed HEAD"

  Scenario: Check a candidate against one persisted approval - changed original
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "changed original"

  Scenario: Check a candidate against one persisted approval - substituted proposal
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "substituted proposal"

  Scenario: Check a candidate against one persisted approval - substituted candidate bytes
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "substituted candidate bytes"

  Scenario: Check a candidate against one persisted approval - candidate path alias
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "candidate path alias"

  Scenario: Check a candidate against one persisted approval - another original guard
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "another original guard"

  Scenario: Check a candidate against one persisted approval - ordinary unchanged
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "accepts" for "ordinary unchanged"

  Scenario: Check a candidate against one persisted approval - ordinary changed guard
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "ordinary changed guard"

  Scenario: Check a candidate against one persisted approval - old record with proposal
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "old record with proposal"

  Scenario: Check a candidate against one persisted approval - wrong signed hash
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "wrong signed hash"

  Scenario: Check a candidate against one persisted approval - damaged receipt
    Then bind-exact-protected-change-to-intent-approval: the approval adapter reports "refuses" for "damaged receipt"
