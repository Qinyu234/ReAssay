module ReassaySession {

  datatype EventKind = Message | Kill

  datatype Event = Event(kind: EventKind, seqNo: nat)

  type Log = seq<Event>

  ghost predicate Killed(log: Log)
  {
    exists i :: 0 <= i < |log| && log[i].kind == EventKind.Kill
  }

  ghost predicate Prefix(before: Log, after: Log)
  {
    |after| >= |before| &&
    forall i :: 0 <= i < |before| ==> after[i] == before[i]
  }

  ghost function Append(log: Log, e: Event): Log
  {
    if Killed(log) then log else log + [e]
  }

  ghost function Kill(log: Log): Log
  {
    if Killed(log) then log else log + [Event(EventKind.Kill, |log|)]
  }

  lemma PrefixReflexive(log: Log)
    ensures Prefix(log, log)
  {
    assert forall i :: 0 <= i < |log| ==> log[i] == log[i];
  }

  lemma LiveHasNoKill(log: Log)
    requires !Killed(log)
    ensures forall i :: 0 <= i < |log| ==> log[i].kind != EventKind.Kill
  {
    forall i | 0 <= i < |log|
      ensures log[i].kind != EventKind.Kill
    {
      if log[i].kind == EventKind.Kill {
        assert Killed(log);
      }
    }
  }

  lemma AppendAfterKillIsNoop(log: Log, e: Event)
    requires Killed(log)
    ensures Append(log, e) == log
  {
  }

  lemma AppendPreservesPrefix(log: Log, e: Event)
    ensures Prefix(log, Append(log, e))
  {
    if Killed(log) {
      AppendAfterKillIsNoop(log, e);
      PrefixReflexive(log);
    } else {
      assert forall i :: 0 <= i < |log| ==> (log + [e])[i] == log[i];
    }
  }

  lemma KillIsTerminal(log: Log)
    ensures Killed(Kill(log))
  {
    if Killed(log) {
    } else {
      assert Kill(log) == log + [Event(EventKind.Kill, |log|)];
      assert (log + [Event(EventKind.Kill, |log|)])[|log|] == Event(EventKind.Kill, |log|);
    }
  }

  lemma KillIsIdempotent(log: Log)
    ensures Kill(Kill(log)) == Kill(log)
  {
    if Killed(log) {
      assert Kill(log) == log;
    } else {
      KillIsTerminal(log);
      assert Kill(Kill(log)) == Kill(log);
    }
  }

  lemma KillPreservesPrefix(log: Log)
    ensures Prefix(log, Kill(log))
  {
    if Killed(log) {
      assert Kill(log) == log;
      PrefixReflexive(log);
    } else {
      assert Kill(log) == log + [Event(EventKind.Kill, |log|)];
      assert forall i :: 0 <= i < |log| ==> (log + [Event(EventKind.Kill, |log|)])[i] == log[i];
    }
  }

  lemma KillLengthWhenLive(log: Log)
    requires !Killed(log)
    ensures |Kill(log)| == |log| + 1
  {
    assert Kill(log) == log + [Event(EventKind.Kill, |log|)];
  }

  lemma KillMarksOnlyAtEnd(log: Log)
    requires !Killed(log)
    ensures Killed(Kill(log))
    ensures Prefix(log, Kill(log))
    ensures |Kill(log)| == |log| + 1
    ensures forall i :: 0 <= i < |Kill(log)| && Kill(log)[i].kind == EventKind.Kill ==> i == |log|
  {
    KillIsTerminal(log);
    KillPreservesPrefix(log);
    KillLengthWhenLive(log);
    LiveHasNoKill(log);
    assert Kill(log) == log + [Event(EventKind.Kill, |log|)];
    forall i | 0 <= i < |Kill(log)|
      ensures Kill(log)[i].kind == EventKind.Kill ==> i == |log|
    {
      if Kill(log)[i].kind == EventKind.Kill && i != |log| {
        assert i < |log|;
        assert Kill(log)[i] == log[i];
        assert log[i].kind == EventKind.Kill;
      }
    }
  }

  lemma AppendDoesNotRewriteKill(log: Log, e: Event)
    requires Killed(log)
    ensures Kill(Append(log, e)) == log
  {
    AppendAfterKillIsNoop(log, e);
    assert Kill(log) == log;
  }

}
