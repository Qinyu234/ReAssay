





















include "World.dfy"
include "Inverse.dfy"

module ReassayComposition {

  import opened ReassayWorld
  import opened ReassayInverse

  
  
  

  
  
  ghost function applySeq(s: S, ops: seq<Op>): S
    decreases |ops|
  {
    if |ops| == 0 then s else applySeq(apply(s, ops[0]), ops[1..])
  }

  
  
  ghost predicate preSeq(s: S, ops: seq<Op>)
    decreases |ops|
  {
    if |ops| == 0 then true
    else pre(s, ops[0]) && preSeq(apply(s, ops[0]), ops[1..])
  }

  
  
  
  
  ghost function inversePlan(s: S, ops: seq<Op>): seq<Op>
    decreases |ops|
  {
    if |ops| == 0 then []
    else inversePlan(apply(s, ops[0]), ops[1..]) + [inverse(s, ops[0])]
  }

  
  ghost function undoSeq(s: S, ops: seq<Op>): S
  {
    applySeq(applySeq(s, ops), inversePlan(s, ops))
  }

  
  
  

  
  
  lemma ApplySeq_Singleton(s: S, op: Op)
    ensures applySeq(s, [op]) == apply(s, op)
  {
  }

  lemma InversePlan_Singleton(s: S, op: Op)
    ensures inversePlan(s, [op]) == [inverse(s, op)]
  {
  }

  
  lemma ApplySeq_Append(s: S, a: seq<Op>, b: seq<Op>)
    ensures applySeq(s, a + b) == applySeq(applySeq(s, a), b)
    decreases |a|
  {
    if |a| == 0 {
      assert a + b == b;
    } else {
      assert (a + b)[0] == a[0];
      assert (a + b)[1..] == a[1..] + b;
      ApplySeq_Append(apply(s, a[0]), a[1..], b);
    }
  }

  
  
  

  
  
  
  
  
  
  
  lemma T4_UndoSeq(s: S, ops: seq<Op>)
    requires preSeq(s, ops)
    ensures undoSeq(s, ops) == s
    decreases |ops|
  {
    if |ops| == 0 {
      assert applySeq(s, ops) == s;
      assert inversePlan(s, ops) == [];
      assert applySeq(s, []) == s;
      assert undoSeq(s, ops) == s;
    } else {
      var a := ops[0];
      var rest := ops[1..];
      assert ops == [a] + rest;

      
      assert pre(s, a);
      assert preSeq(apply(s, a), rest);

      
      assert applySeq(s, ops) == applySeq(apply(s, a), rest);
      assert inversePlan(s, ops) ==
             inversePlan(apply(s, a), rest) + [inverse(s, a)];

      var mid := applySeq(apply(s, a), rest);
      var planRest := inversePlan(apply(s, a), rest);
      var invA := inverse(s, a);
      assert applySeq(s, ops) == mid;

      
      T4_UndoSeq(apply(s, a), rest);
      assert applySeq(mid, planRest) == apply(s, a);

      
      ApplySeq_Append(mid, planRest, [invA]);
      assert applySeq(mid, planRest + [invA]) ==
             applySeq(applySeq(mid, planRest), [invA]);

      assert undoSeq(s, ops) == applySeq(mid, planRest + [invA]);
      assert applySeq(mid, planRest + [invA]) == applySeq(apply(s, a), [invA]);
      assert applySeq(apply(s, a), [invA]) == apply(apply(s, a), invA);

      
      T2_AllOps(s, a);
      assert apply(apply(s, a), invA) == s;
    }
  }

  
  
  
  lemma T4_UndoSeqTwo(s: S, a: Op, b: Op)
    requires pre(s, a)
    requires pre(apply(s, a), b)
    ensures undoSeq(s, [a, b]) ==
            apply(apply(apply(apply(s, a), b), inverse(apply(s, a), b)), inverse(s, a))
  {
    assert preSeq(s, [a, b]);
    T4_UndoSeq(s, [a, b]);
    assert undoSeq(s, [a, b]) == s;

    
    assert [a] + [b] == [a, b];
    ApplySeq_Append(s, [a], [b]);
    ApplySeq_Singleton(s, a);
    ApplySeq_Singleton(apply(s, a), b);
    assert applySeq(s, [a, b]) == apply(apply(s, a), b);

    
    assert inversePlan(s, [a, b]) ==
           inversePlan(apply(s, a), [b]) + [inverse(s, a)];
    InversePlan_Singleton(apply(s, a), b);
    assert inversePlan(s, [a, b]) ==
           [inverse(apply(s, a), b), inverse(s, a)];

    
    assert [inverse(apply(s, a), b)] + [inverse(s, a)] ==
           [inverse(apply(s, a), b), inverse(s, a)];
    ApplySeq_Append(apply(apply(s, a), b),
                    [inverse(apply(s, a), b)],
                    [inverse(s, a)]);
    ApplySeq_Singleton(apply(apply(s, a), b), inverse(apply(s, a), b));
    ApplySeq_Singleton(apply(apply(apply(s, a), b), inverse(apply(s, a), b)),
                       inverse(s, a));
    assert applySeq(apply(apply(s, a), b),
                    [inverse(apply(s, a), b), inverse(s, a)]) ==
           apply(apply(apply(apply(s, a), b), inverse(apply(s, a), b)), inverse(s, a));
  }

  
  
  

  
  
  
  
  
  
  lemma T4_UndoTwo(s: S, a: Op, b: Op)
    requires pre(s, a)
    requires pre(apply(s, a), b)
    ensures apply(apply(apply(s, a), b), inverse(apply(s, a), b)) == apply(s, a)
    ensures apply(apply(apply(apply(s, a), b), inverse(apply(s, a), b)), inverse(s, a)) == s
  {
    T2_AllOps(apply(s, a), b);
    T2_AllOps(s, a);
  }

}
