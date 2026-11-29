import type { Operation } from "./globals.js";

export function undoReason(operation: Operation): string | null {
  if (!operation.finished_at) {
    return `operation ${operation.id} is unfinished`;
  }
  if (operation.undone_by) {
    return `operation ${operation.id} is already undone`;
  }
  if (operation.undo_of) {
    return `operation ${operation.id} is itself an undo operation`;
  }
  const reversible = operation.stages.some((stage) => stage.atoms.some((atom) => !!atom.inverse && (atom.status === "succeeded" || atom.status === "undo_failed")));
  return reversible ? null : `operation ${operation.id} has no committed reversible atom`;
}

export function canUndo(operation: Operation): boolean {
  return undoReason(operation) === null;
}
