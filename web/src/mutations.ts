import { ApiError, asApiError, localError, request } from "./api.js";
import { setBusy, setError, setStatus, state } from "./state.js";
import type { MutationKind, MutationLifecycle, MutationPhase, RetryPolicy } from "./globals.js";

export interface ReconciliationResult {
  status: "refreshed" | "failed";
}

export interface MutationSpec<T> {
  kind: MutationKind;
  path: string;
  body: unknown;
  targetID: string;
  draftToken?: string | null;
  retryPolicy: RetryPolicy;
  reconcileOnFailure?: boolean;
  decoder: (value: unknown) => T;
  reconcile: () => Promise<ReconciliationResult>;
  prove?: () => Promise<boolean>;
  apply?: (value: T, lifecycle: MutationLifecycle) => void | Promise<void>;
  classify?: (value: T) => ApiError | null;
}

export interface MutationOutcome<T> {
  phase: MutationPhase;
  value?: T;
  error?: ApiError;
}

export async function reconciliation(refresh: () => Promise<boolean>): Promise<ReconciliationResult> {
  try {
    return { status: (await refresh()) ? "refreshed" : "failed" };
  } catch {
    return { status: "failed" };
  }
}

export function formResult(outcome: MutationOutcome<unknown>): boolean | "blocked" {
  if (outcome.phase === "succeeded") {
    return true;
  }
  return outcome.phase === "unknown" && !state.lastMutation?.reconciled ? "blocked" : false;
}

async function refreshFailure<T>(spec: MutationSpec<T>, lifecycle: MutationLifecycle, error: ApiError): Promise<void> {
  const result = await spec.reconcile();
  let proven = false;
  if (result.status === "refreshed" && spec.prove) {
    try {
      proven = await spec.prove();
    } catch {
      proven = false;
    }
  }
  lifecycle.reconciled = result.status === "refreshed" && (proven || spec.retryPolicy !== "none");
  const retryAvailable = lifecycle.reconciled && spec.retryPolicy !== "none";
  const suffix = result.status === "refreshed"
    ? retryAvailable
      ? " Authoritative records refreshed; the original request can be retried explicitly."
      : " Authoritative records refreshed, but commit remains unproven and further mutations are blocked."
    : " Authoritative refresh failed; the mutation outcome remains unresolved.";
  const label = retryAvailable
    ? "Retry the same request"
    : spec.retryPolicy === "none" ? "Refresh records only" : "Retry authoritative refresh";
  const action = retryAvailable
    ? (): void => { void run(spec); }
    : (): void => { void refreshFailure(spec, lifecycle, error); };
  setError(`${error.message}${suffix}`, error.code, label, action);
}

async function failure<T>(spec: MutationSpec<T>, lifecycle: MutationLifecycle, error: ApiError): Promise<MutationOutcome<T>> {
  lifecycle.error = error;
  lifecycle.phase = error.ambiguous ? "unknown" : "failed";
  state.lastMutation = lifecycle;
  setError(error.message, error.code);
  if (spec.reconcileOnFailure || error.status === 409 || error.ambiguous) {
    await refreshFailure(spec, lifecycle, error);
  }
  return { phase: lifecycle.phase, error };
}

function busyMatches(id: number): boolean {
  const active: MutationLifecycle | null = state.busy;
  return !!active && active.id === id;
}
export async function run<T>(spec: MutationSpec<T>): Promise<MutationOutcome<T>> {
  const previous = state.lastMutation;
  if (previous?.phase === "unknown" && previous.request.retryPolicy === "none" && !previous.reconciled) {
    const error = localError("reconcile_required", "A previous non-idempotent mutation has an unknown outcome. Refreshing records cannot prove commit; further mutations remain blocked.");
    setStatus(error.message);
    return { phase: "failed", error };
  }
  if (state.busy) {
    const error = localError("mutation_busy", "Another mutation is still pending.");
    setError(error.message, error.code);
    return { phase: "failed", error };
  }
  const id = ++state.mutationGeneration;
  const lifecycle: MutationLifecycle = {
    id,
    kind: spec.kind,
    targetID: spec.targetID,
    phase: "pending",
    request: {
      kind: spec.kind,
      path: spec.path,
      body: spec.body,
      targetID: spec.targetID,
      draftToken: spec.draftToken || null,
      retryPolicy: spec.retryPolicy
    },
    reconciled: false
  };
  state.lastMutation = lifecycle;
  setBusy(lifecycle);
  try {
    let value: T;
    try {
      value = await request(spec.path, { method: "POST", body: spec.body }, spec.decoder);
    } catch (cause) {
      return await failure(spec, lifecycle, asApiError(cause));
    }
    const authoritativeFailure = spec.classify ? spec.classify(value) : null;
    if (authoritativeFailure) {
      return await failure(spec, lifecycle, authoritativeFailure);
    }
    lifecycle.phase = "succeeded";
    if (spec.apply) {
      try {
        await spec.apply(value, lifecycle);
      } catch (cause) {
        const error = asApiError(cause);
        lifecycle.error = error;
        setError(`The mutation response was recorded, but refreshing state failed: ${error.message}`, error.code);
      }
    }
    return { phase: "succeeded", value };
  } finally {
    if (busyMatches(id)) {
      setBusy(null);
    }
  }
}
