module model {
  type State = { intent: int, approved: int, candidate: int, checks: int,
                 modelFor: int, reached: Set[str], replayed: Set[str],
                 evidenceIntent: int, evidenceCandidate: int, evidenceChecks: int,
                 saved: bool, event: str, outcome: str }
  var s: State
  val required = Set("first", "second")

  action init = s' = { intent: 1, approved: 0, candidate: 1, checks: 1,
    modelFor: 0, reached: Set(), replayed: Set(), evidenceIntent: 0,
    evidenceCandidate: 0, evidenceChecks: 0, saved: false, event: "init", outcome: "untried" }
  action approve = s' = { ...s, approved: s.intent, event: "approve", outcome: "untried" }
  action editIntent = s' = { ...s, intent: 2, event: "editIntent", outcome: "untried" }
  action editCandidate = s' = { ...s, candidate: 2, event: "editCandidate", outcome: "untried" }
  action editChecks = s' = { ...s, checks: 2, event: "editChecks", outcome: "untried" }
  action verifyModel = s' = { ...s, modelFor: s.intent, reached: Set(), replayed: Set(),
    saved: false, event: "verifyModel", outcome: "untried" }
  action reach(p: str): bool = all {
    s.modelFor == s.intent,
    s' = { ...s, reached: s.reached.union(Set(p)), event: if (p == "first") "reachFirst" else "reachSecond", outcome: "untried" }
  }
  val sameEvidence = s.evidenceIntent == s.intent and s.evidenceCandidate == s.candidate and s.evidenceChecks == s.checks
  action replay(p: str): bool = all {
    s.modelFor == s.intent and s.approved == s.intent and s.reached.contains(p),
    s' = { ...s, replayed: (if (sameEvidence) s.replayed else Set()).union(Set(p)),
      evidenceIntent: s.intent, evidenceCandidate: s.candidate, evidenceChecks: s.checks,
      saved: false, event: if (p == "first") "replayFirst" else "replaySecond", outcome: "untried" }
  }
  action wrongReplay = all {
    s.reached.contains("second"),
    s' = { ...s, replayed: s.replayed.exclude(Set("second")), saved: false,
      event: "wrongReplay", outcome: "untried" }
  }
  val current = s.intent == s.approved and s.modelFor == s.intent and sameEvidence
                and s.reached == required and s.replayed == required
  action save = s' = { ...s, saved: current, event: "save", outcome: "untried" }
  action loseEvidence = s' = { ...s, saved: false, event: "loseEvidence", outcome: "untried" }
  action resume = s' = { ...s, event: "resume", outcome: if (s.saved and current) "accepted" else "refused" }
  action step = any { approve, editIntent, editCandidate, editChecks, verifyModel,
    reach("first"), reach("second"), replay("first"), replay("second"), wrongReplay,
    save, loseEvidence, resume }
  val noStaleAcceptance = s.outcome != "accepted" or (s.saved and current)
  val proofLayersOrdered = s.replayed.subseteq(s.reached) and s.reached.subseteq(required)
  action afterFirst = init.then(approve).then(verifyModel).then(reach("first")).then(replay("first"))
  action savedExact = afterFirst.then(reach("second")).then(replay("second")).then(save)

  run exactResumeTest = savedExact.then(resume).expect(s.outcome == "accepted")
  run omittedPathTest = afterFirst.then(save).then(resume).expect(s.outcome == "refused")
  run wrongReplayTest = afterFirst.then(reach("second")).then(wrongReplay)
    .then(save).then(resume).expect(s.outcome == "refused")
  run intentDriftTest = savedExact.then(editIntent).then(resume).expect(s.outcome == "refused")
  run candidateDriftTest = savedExact.then(editCandidate).then(resume).expect(s.outcome == "refused")
  run checkDriftTest = savedExact.then(editChecks).then(resume).expect(s.outcome == "refused")
  run missingEvidenceTest = savedExact.then(loseEvidence).then(resume).expect(s.outcome == "refused")
}
