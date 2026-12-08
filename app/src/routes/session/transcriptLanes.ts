export const TRANSCRIPT_BODY_CLASS = 'transcript-body';
export const TRANSCRIPT_TRACE_CLASS = 'transcript-body--trace';

/**
 * Trace mode mirrors the assistant/user lanes while the tool lane stays centered.
 * The CSS hook owns the visual swap; this helper only decides whether it is active.
 */
export function transcriptBodyClass(traceMode: boolean): string {
  return traceMode ? `${TRANSCRIPT_BODY_CLASS} ${TRANSCRIPT_TRACE_CLASS}` : TRANSCRIPT_BODY_CLASS;
}
