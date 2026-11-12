// Excerpt of authority / audit fields from agent-rewind evidence-ledger.ts @ 9adad7b.
// Full file: ../../record.reuse/evidence-ledger.ts — FSL-1.1-ALv2.
// REUSE: shape only; AuthTemplate in auth.rs is our instantiation point.

export interface AuthorityResolver {
  (input: {
    actorId: string;
    onBehalfOf?: string;
    authorityChain?: readonly string[];
    subject: string;
  }): { onBehalfOf: string | null; authorityChain: readonly string[] };
}

export interface AuditEntryAuthSlice {
  actorId: string | null;
  objectId: string | null;
  onBehalfOf: string | null;
  authorityChain: readonly string[];
  action: string;
}
