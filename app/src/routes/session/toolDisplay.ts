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
  str_replace: 'StringReplace',
  str_replace_editor: 'StringReplace',
  apply_patch: 'ApplyPatch',
  apply_patch_v1: 'ApplyPatch',
};

export function displayToolName(op: string): { label: string; raw: string } {
  const raw = op.trim();
  const key = raw.toLowerCase();
  const mapped = INTERNAL_TO_HABIT[key];
  if (mapped) return { label: mapped, raw };
  if (/^[A-Za-z][A-Za-z0-9_]*$/.test(raw) && !raw.startsWith('fs_')) {
    return { label: raw, raw };
  }
  return { label: raw, raw };
}

export function displayOpIntent(op: string, path?: string): string {
  const { label } = displayToolName(op);
  if (path) return `${label} · ${path}`;
  return label;
}
