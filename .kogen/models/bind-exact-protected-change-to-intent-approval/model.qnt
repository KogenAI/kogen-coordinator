module model {
  // Digest equality is abstract. Removing the guard from candidate config
  // never removes its original bytes from the comparison.
  var approved: bool
  var evidence: (bool, bool, bool, bool)
  var validated: bool
  action init = all { approved' = false, evidence' = (true,true,false,true), validated' = false }
  action approve = all { not(approved), approved' = true, evidence' = evidence, validated' = false }
  action candidate = {
    nondet base = Set(true,false).oneOf()
    nondet proposal = Set(true,false).oneOf()
    nondet target = Set(true,false).oneOf()
    nondet guard = Set(true,false).oneOf()
    all { approved, approved' = true, evidence' = (base,proposal,target,guard), validated' = false }
  }
  action validate = all { approved, evidence == (true,true,true,true), approved' = true, evidence' = evidence, validated' = true }
  action step = any { approve, candidate, validate }
  val ExactOnly = validated implies (approved and evidence == (true,true,true,true))
}
