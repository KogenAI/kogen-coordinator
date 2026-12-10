module rollback {
  var currentRef: str
  var landed: bool
  var interrupted: bool
  var proven: bool
  var finished: bool
  var foreignLast: bool
  var rolledBack: bool

  action init = all {
    currentRef' = "start",
    landed' = false,
    interrupted' = false,
    proven' = false,
    finished' = false,
    foreignLast' = false,
    rolledBack' = false,
  }

  action land = all {
    not(landed), not(interrupted), not(finished), currentRef == "start",
    currentRef' = "owned", landed' = true,
    interrupted' = interrupted, proven' = proven, finished' = finished,
    foreignLast' = false, rolledBack' = rolledBack,
  }

  action otherUpdate = all {
    not(finished),
    currentRef' = "other", foreignLast' = true,
    landed' = landed, interrupted' = interrupted, proven' = proven,
    finished' = finished, rolledBack' = rolledBack,
  }

  action interrupt = all {
    not(interrupted), not(finished), interrupted' = true,
    currentRef' = currentRef, landed' = landed, proven' = proven,
    finished' = finished, foreignLast' = foreignLast,
    rolledBack' = rolledBack,
  }

  action establishOwnership = all {
    interrupted, landed, not(proven), not(finished),
    proven' = true,
    currentRef' = currentRef, landed' = landed, interrupted' = interrupted,
    finished' = finished, foreignLast' = foreignLast,
    rolledBack' = rolledBack,
  }

  action finish = all {
    interrupted, not(finished), (not(landed) or proven),
    currentRef' = if (proven and currentRef == "owned") "start" else currentRef,
    rolledBack' = (proven and currentRef == "owned"),
    finished' = true,
    landed' = landed, interrupted' = interrupted, proven' = proven,
    foreignLast' = foreignLast,
  }

  action stay = all {
    finished,
    currentRef' = currentRef, landed' = landed, interrupted' = interrupted,
    proven' = proven, finished' = finished,
    foreignLast' = foreignLast, rolledBack' = rolledBack,
  }

  action step = any { land, otherUpdate, interrupt, establishOwnership, finish, stay }

  val ForeignRefSurvives = foreignLast implies currentRef == "other"
  val OwnedCommitRollsBack = (finished and landed and not(foreignLast)) implies currentRef == "start"
  val RollbackRequiresOwnership = rolledBack implies (interrupted and landed and proven and not(foreignLast))
}
