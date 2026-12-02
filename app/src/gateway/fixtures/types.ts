/**
 * The shape of one fixture transaction.
 *
 * A `TxFixture` becomes exactly one `tx_log` row: `ops` are the compiled forward
 * steps, `is_reversible = 0` rows must carry a `descriptor_json` and may not
 * move the branch head (the DDL CHECK enforces this on the real store).
 */

import type { TreeOp } from './tree';

export interface TxFixture {
  branch_id: string;
  writer_principal: string;
  ops: TreeOp[];
  is_reversible?: 0 | 1;
  descriptor_json?: string;
  /** One-line writer summary, surfaced in SCM group headers and node tooltips. */
  summary: string;
  invocation_ids?: string[];
  /** Seconds since the previous transaction anywhere in the workspace. */
  gap_s: number;
  session_id?: string;
}
