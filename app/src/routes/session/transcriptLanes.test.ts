import { describe, expect, it } from 'vitest';
import {
  TRANSCRIPT_BODY_CLASS,
  TRANSCRIPT_TRACE_CLASS,
  transcriptBodyClass,
} from './transcriptLanes';

describe('transcriptBodyClass', () => {
  it('keeps the default lane layout when trace mode is off', () => {
    expect(transcriptBodyClass(false)).toBe(TRANSCRIPT_BODY_CLASS);
  });

  it('enables the trace lane swap when trace mode is on', () => {
    expect(transcriptBodyClass(true)).toBe(`${TRANSCRIPT_BODY_CLASS} ${TRANSCRIPT_TRACE_CLASS}`);
  });
});
