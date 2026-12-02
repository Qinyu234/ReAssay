/**
 * Agent-facing tool labels (habit: Read / Edit / StringReplace — not sed).
 *
 * Canonical `fs_*` names stay in Sigma / lowering; chrome shows IDE·Cursor verbs.
 */

const INTERNAL_TO_HABIT: Record<string, string> = {
  fs_cat: 'Read',
  fs_sed_r: 'Read',
  fs_sed: 'Edit',
  fs_tee: 'Write',
  fs_ls: 'Glob',
  fs_grep: 'Grep',
  fs_stat: 'Stat',
  fs_rm: 'Delete',
  fs_mv: 'Move',
  fs_mkdir: 'Mkdir',
  // Common model-visible aliases already habit-shaped — pass through via lookup miss.
  str_replace: 'StringReplace',
  str_replace_editor: 'StringReplace',
  apply_patch: 'ApplyPatch',
  apply_patch_v1: 'ApplyPatch',
};

/** Human label for tool cards / approvals. Title keeps the raw op when remapped. */
export function displayToolName(op: string): { label: string; raw: string } {
  const raw = op.trim();
  const key = raw.toLowerCase();
  const mapped = INTERNAL_TO_HABIT[key];
  if (mapped) return { label: mapped, raw };
  // Prefer PascalCase-ish vendor names as-is (Read, Edit, Grep…).
  if (/^[A-Za-z][A-Za-z0-9_]*$/.test(raw) && !raw.startsWith('fs_')) {
    return { label: raw, raw };
  }
  return { label: raw, raw };
}

/** Short intent line when an approval ticket only has a canonical fs_* op. */
export function displayOpIntent(op: string, path?: string): string {
  const { label } = displayToolName(op);
  if (path) return `${label} · ${path}`;
  return label;
}
