import { useCallback, useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useGateway, useNotifications } from '../state/gateway';
import { useCursor } from '../state/cursor';
import { useViewStore } from '../state/stores';
import { getAdminToken } from '../state/adminToken';
import type {
  ContextEvent,
  SessionRow,
  Ticket,
  SpanRow,
  SpanEventRow,
  ModelSpec,
} from '../gateway/types';
import { displayToolName } from './session/toolDisplay';
import { canonicalJson, EventRows, UNRECORDED, UNAVAILABLE } from './session/Inspection';
import { transcriptBodyClass } from './session/transcriptLanes';
import {
  drainApprovalList,
  drainContextEvents,
  drainTraceQuery,
  PAGE_LIMIT,
} from './session/paginationDrain';

type ProviderId = 'ollama' | 'local-openai-compat' | 'mock-deterministic';
type Effort = 'off' | 'low' | 'medium' | 'high';
type StatusTone = 'info' | 'ok' | 'warn' | 'error';

interface StatusBanner {
  tone: StatusTone;
  text: string;
}

interface SystemNote {
  id: string;
  title: string;
  lines: string[];
}

interface SlashCommand {
  name: string;
  usage: string;
  description: string;
  takesArg: boolean;
}

const PRESET_TOOLS = ['Read', 'Edit', 'Write', 'Grep', 'Glob', 'Command'] as const;

const PROVIDERS: Array<{ id: ProviderId; endpoint: string; label: string }> = [
  { id: 'ollama', endpoint: 'ep_local', label: 'ollama (local, no key)' },
  { id: 'local-openai-compat', endpoint: 'ep_local_compat', label: 'local-openai-compat' },
  { id: 'mock-deterministic', endpoint: 'ep_mock', label: 'mock-deterministic' },
];

const MODEL_CATALOG: Record<ProviderId, string[]> = {
  ollama: ['qwen3.5:4b', 'qwen3.5:14b', 'deepseek-r1:8b', 'llama3.3:8b'],
  'local-openai-compat': ['qwen3.5-coder', 'deepseek-v4.1-flash'],
  'mock-deterministic': ['reassay-replay-v1'],
};

const EFFORTS: Effort[] = ['off', 'low', 'medium', 'high'];

const DEFAULT_SPEC: ModelSpec = {
  provider: 'ollama',
  endpoint_id: 'ep_local',
  model_id: 'qwen3.5:4b',
  reasoning_config: { effort: 'medium' },
};

const SLASH_COMMANDS: SlashCommand[] = [
  {
    name: 'model',
    usage: '/model <provider/model>',
    description: 'Switch provider and model for this session composer.',
    takesArg: true,
  },
  {
    name: 'effort',
    usage: '/effort <off|low|medium|high>',
    description: 'Set reasoning_config.effort for the active model.',
    takesArg: true,
  },
  {
    name: 'preset',
    usage: '/preset',
    description: 'Inspect the six frozen Preset tools and the CAS base snapshot.',
    takesArg: false,
  },
  {
    name: 'compact',
    usage: '/compact',
    description: 'Preview context compaction status without rewriting history.',
    takesArg: false,
  },
  {
    name: 'fork',
    usage: '/fork',
    description: 'Fork a branch from the current snapshot and follow its head.',
    takesArg: false,
  },
  {
    name: 'rewind',
    usage: '/rewind',
    description: 'Forward-compensating conversation rollback to the previous turn.',
    takesArg: false,
  },
  {
    name: 'approvals',
    usage: '/approvals',
    description: 'List or jump to pending approval tickets for this session.',
    takesArg: false,
  },
  {
    name: 'clear',
    usage: '/clear',
    description: 'Clear the local draft and command notice.',
    takesArg: false,
  },
];

export function SessionRoute() {
  const { id } = useParams<{ id: string }>();
  const routeSessionId = id ?? 's_01';
  const gateway = useGateway();
  const navigate = useNavigate();
  const pinned = useCursor((s) => s.pinned);
  const cursorSnap = useCursor((s) => s.snap_id);
  const cursorBranch = useCursor((s) => s.branch_id);
  const follow = useCursor((s) => s.follow);
  const transcriptTraceMode = useViewStore((s) => s.transcriptTraceMode);
  const setTranscriptTraceMode = useViewStore((s) => s.setTranscriptTraceMode);
  const [selectedSessionId, setSelectedSessionId] = useState<string | null>(routeSessionId);
  const [session, setSession] = useState<SessionRow | null>(null);
  const [events, setEvents] = useState<ContextEvent[]>([]);
  const [sessions, setSessions] = useState<SessionRow[]>([]);
  const [pending, setPending] = useState<Ticket[]>([]);
  const [spans, setSpans] = useState<SpanRow[]>([]);
  const [spanEvents, setSpanEvents] = useState<SpanEventRow[]>([]);
  const [eventsHasMore, setEventsHasMore] = useState(false);
  const [eventsNextCursor, setEventsNextCursor] = useState<string | undefined>(undefined);
  const [eventsUnavailable, setEventsUnavailable] = useState(false);
  const [eventsError, setEventsError] = useState<string | null>(null);
  const [spansHasMore, setSpansHasMore] = useState(false);
  const [spansNextCursor, setSpansNextCursor] = useState<string | undefined>(undefined);
  const [spansUnavailable, setSpansUnavailable] = useState(false);
  const [spansError, setSpansError] = useState<string | null>(null);
  const [pendingError, setPendingError] = useState<string | null>(null);
  const [pendingUnavailable, setPendingUnavailable] = useState(false);
  const [pendingHasMore, setPendingHasMore] = useState(false);
  const [pendingNextCursor, setPendingNextCursor] = useState<string | undefined>(undefined);
  const [streaming, setStreaming] = useState('');
  const [draft, setDraft] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [modelSpec, setModelSpec] = useState<ModelSpec>(DEFAULT_SPEC);
  const [baseSnap, setBaseSnap] = useState('');
  const [boundarySeq, setBoundarySeq] = useState(0);
  const [notes, setNotes] = useState<SystemNote[]>([]);
  const [status, setStatus] = useState<StatusBanner | null>(null);
  const [slashOpen, setSlashOpen] = useState(false);
  const [slashIndex, setSlashIndex] = useState(0);
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);
  const baselineSpec = useRef<ModelSpec>(DEFAULT_SPEC);

  const sessionId = selectedSessionId;
  const contextId = session?.active_context_id ?? '';
  const effort = effortOf(modelSpec);
  const specChanged = !specEquals(modelSpec, baselineSpec.current);
  const lastSeq = events.length ? events[events.length - 1].seq : 0;

  const reloadEvents = useCallback(async (): Promise<boolean> => {
    if (!contextId) {
      setEvents([]);
      setBoundarySeq(0);
      setEventsHasMore(false);
      setEventsNextCursor(undefined);
      setEventsUnavailable(false);
      setEventsError(null);
      return true;
    }
    try {
      const drained = await drainContextEvents((cursor) =>
        gateway['context.read']({ context_id: contextId, limit: PAGE_LIMIT, cursor }),
      );
      setEvents(drained.items);
      setBoundarySeq(drained.boundary_seq);
      setEventsHasMore(drained.has_more);
      setEventsNextCursor(drained.next_cursor);
      setEventsUnavailable(false);
      setEventsError(null);
      return true;
    } catch (err) {
      setEventsUnavailable(true);
      setEventsError(messageOf(err));
      return false;
    }
  }, [gateway, contextId]);

  const reloadPending = useCallback(async () => {
    try {
      const drained = await drainApprovalList((cursor) =>
        gateway['approval.list']({ status: 'pending', limit: PAGE_LIMIT, cursor }),
      );
      setPending(
        sessionId ? drained.items.filter((t) => t.session_id === sessionId) : drained.items,
      );
      setPendingHasMore(drained.has_more);
      setPendingNextCursor(drained.next_cursor);
      setPendingError(null);
      setPendingUnavailable(false);
    } catch (err) {
      setPendingError(messageOf(err));
      setPendingUnavailable(true);
    }
  }, [gateway, sessionId]);

  const reloadSpans = useCallback(async () => {
    if (!sessionId) {
      setSpans([]);
      setSpanEvents([]);
      setSpansHasMore(false);
      setSpansNextCursor(undefined);
      setSpansUnavailable(false);
      setSpansError(null);
      return;
    }
    try {
      const drained = await drainTraceQuery((cursor) =>
        gateway['trace.query']({ session_id: sessionId, limit: PAGE_LIMIT, cursor }),
      );
      setSpans(drained.items);
      setSpanEvents(drained.events);
      setSpansHasMore(drained.has_more);
      setSpansNextCursor(drained.next_cursor);
      setSpansUnavailable(false);
      setSpansError(null);
    } catch (err) {
      setSpansUnavailable(true);
      setSpansError(messageOf(err));
    }
  }, [gateway, sessionId]);

  useEffect(() => {
    setSelectedSessionId(routeSessionId);
  }, [routeSessionId]);

  useEffect(() => {
    void reloadSpans();
  }, [reloadSpans]);

  useEffect(() => {
    void reloadEvents();
  }, [reloadEvents]);

  useEffect(() => {
    let cancelled = false;
    if (!sessionId) {
      setSession(null);
      setEvents([]);
      setBoundarySeq(0);
      setEventsUnavailable(false);
      setEventsError(null);
      setEventsHasMore(false);
      setEventsNextCursor(undefined);
      setBaseSnap('');
      void reloadPending();
      return () => {
        cancelled = true;
      };
    }
    setSession(null);
    setEvents([]);
    setBoundarySeq(0);
    setEventsUnavailable(false);
    setEventsError(null);
    setEventsHasMore(false);
    setEventsNextCursor(undefined);
    setNotes([]);
    setSlashOpen(false);
    void (async () => {
      try {
        const s = await gateway['session.get']({ session_id: sessionId });
        if (cancelled) return;
        setSession(s);
        const normalized = normalizeSpec(s.model_spec);
        baselineSpec.current = normalized;
        setModelSpec(normalized);
        try {
          const head = await gateway['branch.head']({ branch_id: s.branch_id });
          if (!cancelled) setBaseSnap(head.head_snap_id);
        } catch {
          if (!cancelled) setBaseSnap('');
        }
        if (cancelled) return;
        await reloadPending();
      } catch (err) {
        if (!cancelled) {
          const message = messageOf(err);
          setError(message);
          setEventsUnavailable(true);
          setEventsError(message);
          setEventsHasMore(false);
          setEventsNextCursor(undefined);
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [gateway, sessionId, reloadPending]);

  useEffect(() => {
    let cancelled = false;
    gateway['session.list']({ limit: 200 })
      .then((page) => {
        if (!cancelled) setSessions(page.items);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [gateway]);

  useNotifications('*', (n) => {
    if (n.event === 'stream.delta' && contextId && n.context_id === contextId) {
      setStreaming((prev) => prev + n.delta);
      return;
    }
    if (n.event === 'context.event_appended' && contextId && n.context_id === contextId) {
      setStreaming('');
      void reloadEvents();
      return;
    }
    if (
      n.event === 'approval.requested' ||
      n.event === 'wait_state.changed' ||
      n.event === 'session.changed'
    ) {
      void reloadPending();
      return;
    }
    if (n.event === 'span.opened' || n.event === 'span.closed') {
      void reloadSpans();
    }
  });

  const slashQuery =
    slashOpen && draft.startsWith('/') ? draft.slice(1).split(/\s+/)[0].toLowerCase() : '';
  const slashMatches = SLASH_COMMANDS.filter((item) => item.name.startsWith(slashQuery));
  const showSlash =
    slashOpen && draft.startsWith('/') && !draft.includes(' ') && slashMatches.length > 0;
  const activeSlashIndex = Math.min(slashIndex, Math.max(0, slashMatches.length - 1));

  const addNote = (title: string, lines: string[]) => {
    setNotes((prev) => [...prev, { id: `note_${Date.now()}_${prev.length}`, title, lines }]);
  };

  const send = async () => {
    if (pinned || !session || !sessionId) return;
    const text = draft.trim();
    if (!text) return;
    setDraft('');
    setSlashOpen(false);
    setError(null);
    try {
      const token = getAdminToken() ?? 'mock';
      const payload = specChanged
        ? `[model: ${modelSpec.provider}/${modelSpec.model_id} | effort: ${effort}]\n${text}`
        : text;
      await gateway['context.append']({
        context_id: contextId,
        role: 'user',
        text: payload,
        principal_token: token,
      });
      await gateway['context.send']({
        context_id: contextId,
        idempotency_key: `k_${Date.now()}`,
        principal_token: token,
      });
      const reloaded = await reloadEvents();
      setStatus({
        tone: reloaded ? 'ok' : 'warn',
        text: reloaded
          ? `Sent with ${modelSpec.provider}/${modelSpec.model_id} at effort ${effort}.`
          : `Message sent; transcript reload unavailable. ${modelSpec.provider}/${modelSpec.model_id} at effort ${effort}.`,
      });
    } catch (err) {
      setError(messageOf(err));
    }
  };

  const executeSlash = async (raw: string) => {
    const trimmed = raw.trim();
    if (!trimmed.startsWith('/')) return;
    const parts = trimmed.slice(1).split(/\s+/);
    const name = (parts[0] ?? '').toLowerCase();
    const arg = parts.slice(1).join(' ').trim();
    setSlashOpen(false);
    setStatus(null);
    setError(null);

    if (name === 'clear') {
      setDraft('');
      setStatus(null);
      return;
    }

    if (name === 'model') {
      if (!arg) {
        setStatus({ tone: 'warn', text: 'Usage: /model <provider/model>' });
        return;
      }
      const slash = arg.indexOf('/');
      const provider = slash > 0 ? arg.slice(0, slash) : '';
      const model = slash > 0 ? arg.slice(slash + 1) : '';
      if (!isProvider(provider) || !MODEL_CATALOG[provider].includes(model)) {
        setStatus({
          tone: 'error',
          text: 'Unknown provider/model. Try /model ollama/qwen3.5:4b.',
        });
        return;
      }
      setModelSpec({
        provider,
        endpoint_id: endpointFor(provider),
        model_id: model,
        reasoning_config: { ...(modelSpec.reasoning_config ?? {}), effort },
      });
      setStatus({ tone: 'ok', text: `Model set to ${provider}/${model}.` });
      return;
    }

    if (name === 'effort') {
      if (!isEffort(arg)) {
        setStatus({ tone: 'warn', text: 'Usage: /effort <off|low|medium|high>' });
        return;
      }
      setModelSpec((prev) => ({
        ...prev,
        reasoning_config: { ...(prev.reasoning_config ?? {}), effort: arg },
      }));
      setStatus({ tone: 'ok', text: `Think effort set to ${arg}.` });
      return;
    }

    if (name === 'preset') {
      addNote('Preset tools and CAS base', [
        `Six frozen Preset tools: ${PRESET_TOOLS.join(', ')}`,
        `CAS base snapshot: ${baseSnap || cursorSnap || 'unresolved'}`,
        'Read-tier tools run silently; writes request inline approval.',
      ]);
      setStatus({
        tone: 'ok',
        text: 'Preset tools and CAS base snapshot added to the transcript.',
      });
      return;
    }

    if (name === 'compact') {
      setStatus({
        tone: 'info',
        text: `Compaction preview: ${events.length} events, boundary seq ${boundarySeq || lastSeq || 0}. session.compact is a planned fold into system_summary; history is not rewritten.`,
      });
      return;
    }

    if (name === 'fork') {
      if (!session) {
        setStatus({ tone: 'error', text: 'Select a session before forking.' });
        return;
      }
      try {
        const token = getAdminToken() ?? 'mock';
        const head = await gateway['branch.head']({ branch_id: session.branch_id });
        const result = await gateway['history.fork']({
          snap_id: head.head_snap_id,
          target_mount_path: `/scratch/fork_${Date.now()}`,
          principal_token: token,
        });
        const info = await gateway['snapshot.get']({ snap_id: result.new_snap_id });
        follow(result.branch_id, result.new_snap_id, info.hlc);
        setBaseSnap(result.new_snap_id);
        setStatus({
          tone: 'ok',
          text: `Forked ${result.branch_id} at ${result.new_snap_id}; the shared cursor follows the new head.`,
        });
      } catch (err) {
        setStatus({ tone: 'error', text: messageOf(err) });
      }
      return;
    }

    if (name === 'rewind') {
      if (!session) {
        setStatus({ tone: 'error', text: 'Select a session before rewinding.' });
        return;
      }
      try {
        const token = getAdminToken() ?? 'mock';
        const previousSeq = Math.max(1, lastSeq - 1);
        const result = await gateway['history.rollback_to']({
          object: { kind: 'conversation', ref: session.session_id },
          target: { tx_seq: previousSeq },
          principal_token: token,
        });
        const info = await gateway['snapshot.get']({ snap_id: result.new_snap_id });
        follow(session.branch_id, result.new_snap_id, info.hlc);
        await reloadEvents();
        setStatus({
          tone: 'ok',
          text: `comp.restore_workflow_state created ${result.new_snap_id}; crossed irreversible boundaries: ${result.crossed_irreversible.length}.`,
        });
      } catch (err) {
        setStatus({ tone: 'error', text: messageOf(err) });
      }
      return;
    }

    if (name === 'approvals') {
      if (pending.length === 0) {
        setStatus({ tone: 'info', text: 'No pending approval tickets for this session.' });
        return;
      }
      setStatus({
        tone: 'warn',
        text: `Pending tickets: ${pending.map((ticket) => ticket.ticket_id).join(', ')}`,
      });
      navigate('/approvals');
      return;
    }

    setStatus({ tone: 'error', text: `Unknown command: /${name}. Type / to browse commands.` });
  };

  const activateSlash = (item: SlashCommand) => {
    if (item.takesArg) {
      setDraft(`${item.usage.split(' ')[0]} `);
      setSlashOpen(false);
      setStatus({ tone: 'info', text: `${item.usage} - press Enter to run.` });
      textareaRef.current?.focus();
      return;
    }
    void executeSlash(item.usage.split(' ')[0]);
  };

  const changeProvider = (next: ProviderId) => {
    setModelSpec((prev) => {
      const models = MODEL_CATALOG[next];
      const model_id = models.includes(prev.model_id) ? prev.model_id : models[0];
      return {
        provider: next,
        endpoint_id: endpointFor(next),
        model_id,
        reasoning_config: { ...(prev.reasoning_config ?? {}), effort: effortOf(prev) },
      };
    });
    setStatus({ tone: 'info', text: `Provider set to ${next}.` });
  };

  const changeModel = (next: string) => {
    setModelSpec((prev) => ({ ...prev, model_id: next }));
    setStatus({ tone: 'info', text: `Model set to ${next}.` });
  };

  const changeEffort = (next: Effort) => {
    setModelSpec((prev) => ({
      ...prev,
      reasoning_config: { ...(prev.reasoning_config ?? {}), effort: next },
    }));
    setStatus({ tone: 'info', text: `Think effort set to ${next}.` });
  };

  const focusSlash = () => {
    setDraft('/');
    setSlashOpen(true);
    setSlashIndex(0);
    requestAnimationFrame(() => textareaRef.current?.focus());
  };

  const closeSession = () => {
    setSelectedSessionId(null);
    setDraft('');
    setSlashOpen(false);
    setStreaming('');
    setError(null);
    setStatus({
      tone: 'info',
      text: 'Session cleared. The shared time cursor now has a global scope.',
    });
  };

  const reselectSession = () => {
    setSelectedSessionId('s_01');
    setStatus({ tone: 'info', text: 'Session s_01 selected.' });
    if (routeSessionId !== 's_01') navigate('/s/s_01');
  };

  return (
    <section className="surface">
      <header className="toolbar surface-head">
        <div className="surface-title">
          <span className="surface-kicker mono">Surface 2</span>
          <strong>Agent / Session</strong>
        </div>
        <span className="mono muted">{sessionId ?? 'no session'}</span>
        {session ? (
          <span className={`pill ${session.wait_state}`}>{session.wait_state}</span>
        ) : null}
        {session?.tainted_private ? <span className="chip chip--taint">private</span> : null}
        <span className="toolbar-spacer" />
        {session ? <span className="mono muted small">br {session.branch_id}</span> : null}
        <span className="mono muted small" title={`${modelSpec.provider}/${modelSpec.model_id}`}>
          {modelSpec.provider}/{modelSpec.model_id} · effort:{effort}
        </span>
        {modelSpec.provider === 'mock-deterministic' ? (
          <span className="chip chip--pinned">mock deterministic</span>
        ) : null}
        {modelSpec.provider === 'ollama' ? (
          <span className="chip chip--live">local · no key</span>
        ) : null}
        <span className={`chip${pinned ? ' chip--pinned' : ' chip--live'}`}>
          {pinned ? 'pinned · read only' : 'follow head'}
        </span>
        {sessionId ? (
          <button
            className={`btn btn--sm ${transcriptTraceMode ? 'primary' : 'btn--ghost'}`}
            type="button"
            aria-pressed={transcriptTraceMode}
            onClick={() => setTranscriptTraceMode(!transcriptTraceMode)}
            title="Mirror the assistant and user lanes; the tool lane stays centered."
          >
            Trace lanes
          </button>
        ) : null}
        {sessionId ? (
          <button className="btn btn--sm btn--ghost" type="button" onClick={closeSession}>
            Close session
          </button>
        ) : (
          <button className="btn btn--sm primary" type="button" onClick={reselectSession}>
            Re-select s_01
          </button>
        )}
      </header>
      <div className="surface-3col">
        <aside className="panel panel--nav">
          <div className="panel-head">
            <span>Sessions</span>
            <span className="panel-head__meta mono">{sessions.length}</span>
          </div>
          <div className="panel-body">
            <ul className="list session-list">
              {sessions.map((s) => (
                <li key={s.session_id}>
                  <Link
                    className={`list-item session-item${s.session_id === sessionId ? ' active' : ''}`}
                    to={`/s/${s.session_id}`}
                    onClick={() => setSelectedSessionId(s.session_id)}
                    aria-current={s.session_id === sessionId ? 'page' : undefined}
                  >
                    <span className="mono truncate">{s.session_id}</span>
                    <span className={`pill ${s.wait_state}`}>{s.wait_state}</span>
                  </Link>
                </li>
              ))}
            </ul>
            {!sessionId ? (
              <div className="no-session-hint">
                <p className="muted small">
                  No session selected. The shared cursor is in global time scope. Use Re-select s_01
                  in the toolbar to bind a session.
                </p>
              </div>
            ) : null}
          </div>
        </aside>
        <main
          className={`center-stage transcript-stage${sessionId ? '' : ' center-stage--borderless'}`}
        >
          <div className="panel-head">
            <span>{sessionId ? 'Transcript' : 'Global time scope'}</span>
            <span className="panel-head__meta mono">
              {sessionId
                ? `${events.length} events · last seq ${lastSeq}`
                : `snap ${cursorSnap || '-'} · br ${cursorBranch || '-'}`}
            </span>
          </div>
          {sessionId ? (
            <>
              <SectionStatus
                section="events"
                has_more={eventsHasMore}
                next_cursor={eventsNextCursor}
                unavailable={eventsUnavailable}
                error={eventsError}
              />
              <div
                className={`panel-body ${transcriptBodyClass(transcriptTraceMode)}`}
                aria-live="polite"
              >
                {events.map((event) => (
                  <EventRows
                    key={event.seq}
                    event={event}
                    spans={spans}
                    spanEvents={spanEvents}
                    contextId={session?.active_context_id}
                  />
                ))}
                {notes.map((note) => (
                  <div className="card transcript-row role-assistant system-note" key={note.id}>
                    <div className="card-head">
                      <span className="badge">system note</span>
                      <span className="muted mono small">local preview</span>
                    </div>
                    <div className="card-body">
                      <strong>{note.title}</strong>
                      {note.lines.map((line, index) => (
                        <p className="block-text" key={`${note.id}_${index}`}>
                          {line}
                        </p>
                      ))}
                    </div>
                  </div>
                ))}
                {streaming ? (
                  <div className="card transcript-row role-assistant streaming-card">
                    <span className="badge">assistant</span>
                    <p className="streaming-text">{streaming}</p>
                    <span className="caret" aria-hidden="true" />
                  </div>
                ) : null}
                {events.length === 0 && notes.length === 0 && !streaming ? (
                  <div className="empty">No events.</div>
                ) : null}
              </div>
              <div className="composer">
                {pinned ? (
                  <div className="notice notice--pinned">
                    Pinned view is read-only. Follow head or fork from the scrubber to send a
                    message.
                  </div>
                ) : null}
                <div className="composer-controls">
                  <button
                    className="btn btn--sm btn--ghost slash-trigger"
                    type="button"
                    onClick={focusSlash}
                  >
                    / Commands
                  </button>
                  <label className="composer-select-wrap">
                    <span className="composer-select-label">Provider</span>
                    <select
                      className="composer-select"
                      aria-label="Provider"
                      value={modelSpec.provider}
                      onChange={(event) => changeProvider(event.target.value as ProviderId)}
                    >
                      {PROVIDERS.map((provider) => (
                        <option key={provider.id} value={provider.id}>
                          {provider.label}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label className="composer-select-wrap">
                    <span className="composer-select-label">Model</span>
                    <select
                      className="composer-select"
                      aria-label="Model"
                      value={modelSpec.model_id}
                      onChange={(event) => changeModel(event.target.value)}
                    >
                      {modelOptions(modelSpec.provider).map((model) => (
                        <option key={model} value={model}>
                          {model}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label className="composer-select-wrap">
                    <span className="composer-select-label">Think effort</span>
                    <select
                      className="composer-select"
                      aria-label="Think effort"
                      value={effort}
                      onChange={(event) => changeEffort(event.target.value as Effort)}
                    >
                      {EFFORTS.map((level) => (
                        <option key={level} value={level}>
                          {level}
                        </option>
                      ))}
                    </select>
                  </label>
                  <span className={`chip${specChanged ? ' chip--pinned' : ''}`}>
                    {specChanged ? 'composer override' : 'local default'}
                  </span>
                </div>
                {showSlash ? (
                  <div
                    className="slash-popover"
                    id="slash-command-menu"
                    role="listbox"
                    aria-label="Slash commands"
                  >
                    {slashMatches.map((item, index) => (
                      <button
                        key={item.name}
                        id={`slash-${item.name}`}
                        type="button"
                        role="option"
                        aria-selected={index === activeSlashIndex}
                        className={`slash-item${index === activeSlashIndex ? ' active' : ''}`}
                        onMouseDown={(event) => event.preventDefault()}
                        onClick={() => activateSlash(item)}
                      >
                        <span className="slash-cmd mono">{item.usage}</span>
                        <span className="slash-desc">{item.description}</span>
                      </button>
                    ))}
                  </div>
                ) : null}
                <textarea
                  ref={textareaRef}
                  className="textarea"
                  rows={3}
                  placeholder={
                    pinned ? 'Pinned view - sending is disabled' : 'Message the agent...'
                  }
                  value={draft}
                  disabled={pinned}
                  aria-label="Composer message"
                  aria-controls="slash-command-menu"
                  aria-expanded={showSlash}
                  aria-autocomplete="list"
                  onChange={(event) => {
                    const next = event.target.value;
                    setDraft(next);
                    if (next.startsWith('/') && !next.includes(' ')) {
                      setSlashOpen(true);
                      setSlashIndex(0);
                    } else {
                      setSlashOpen(false);
                    }
                  }}
                  onKeyDown={(event) => {
                    const text = draft.trim();
                    if (showSlash) {
                      if (event.key === 'ArrowDown') {
                        event.preventDefault();
                        setSlashIndex((prev) => (prev + 1) % slashMatches.length);
                        return;
                      }
                      if (event.key === 'ArrowUp') {
                        event.preventDefault();
                        setSlashIndex(
                          (prev) => (prev - 1 + slashMatches.length) % slashMatches.length,
                        );
                        return;
                      }
                      if (event.key === 'Escape') {
                        event.preventDefault();
                        setSlashOpen(false);
                        return;
                      }
                      if (event.key === 'Enter' && !event.shiftKey) {
                        event.preventDefault();
                        if (!text.includes(' ') && slashMatches[activeSlashIndex]) {
                          activateSlash(slashMatches[activeSlashIndex]);
                        } else {
                          void executeSlash(text);
                        }
                        return;
                      }
                    }
                    if (event.key === 'Enter' && !event.shiftKey && text.startsWith('/')) {
                      event.preventDefault();
                      void executeSlash(text);
                      return;
                    }
                    if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
                      event.preventDefault();
                      void send();
                    }
                  }}
                />
                {status ? (
                  <div className={`composer-status composer-status--${status.tone}`} role="status">
                    {status.text}
                  </div>
                ) : null}
                <div className="composer-actions">
                  <span className="composer-hint mono">
                    Enter runs a slash command · Ctrl/Cmd+Enter sends
                  </span>
                  <button
                    className="btn primary"
                    type="button"
                    onClick={() => void send()}
                    disabled={pinned || !draft.trim()}
                  >
                    Send
                  </button>
                </div>
                {error ? <div className="error-text">{error}</div> : null}
              </div>
            </>
          ) : (
            <div className="panel-body no-session-state" role="status">
              <strong>No session selected</strong>
              <p>
                The workspace time cursor is now global. Selecting a session binds the transcript,
                approvals, and composer to its context.
              </p>
              <button className="btn btn--sm primary" type="button" onClick={reselectSession}>
                Return to s_01
              </button>
            </div>
          )}
        </main>
        <aside className="panel panel--inspector">
          <div className="panel-head">
            <span>
              {sessionId && pending.length
                ? 'Pending approvals'
                : sessionId
                  ? 'Context'
                  : 'Global scope'}
            </span>
            <span className="panel-head__meta mono">{pending.length}</span>
          </div>
          <div className="panel-body">
            {sessionId ? (
              <>
                <SectionStatus
                  section="pending"
                  has_more={pendingHasMore}
                  next_cursor={pendingNextCursor}
                  unavailable={pendingUnavailable}
                  error={pendingError}
                />
                {pending.length > 0
                  ? pending.map((ticket) => (
                      <TicketCard
                        key={ticket.ticket_id}
                        ticket={ticket}
                        onDone={() => void reloadPending()}
                        onError={(message) => {
                          setError(message);
                          setPendingError(message);
                        }}
                      />
                    ))
                  : null}
                <SectionStatus
                  section="spans"
                  has_more={spansHasMore}
                  next_cursor={spansNextCursor}
                  unavailable={spansUnavailable}
                  error={spansError}
                />
                <ContextInspector
                  session={session}
                  contextId={contextId}
                  events={events}
                  lastSeq={lastSeq}
                  boundarySeq={boundarySeq}
                  baseSnap={baseSnap || cursorSnap}
                  modelSpec={modelSpec}
                  effort={effort}
                />
              </>
            ) : (
              <div className="no-session-state">
                <strong>Global time scope</strong>
                <div className="kv-row">
                  <span className="muted">snap</span>
                  <span className="mono truncate">{cursorSnap || '-'}</span>
                </div>
                <div className="kv-row">
                  <span className="muted">branch</span>
                  <span className="mono truncate">{cursorBranch || '-'}</span>
                </div>
                <div className="kv-row">
                  <span className="muted">global pending</span>
                  <span className="mono">{pending.length}</span>
                </div>
                <SectionStatus
                  section="pending"
                  has_more={pendingHasMore}
                  next_cursor={pendingNextCursor}
                  unavailable={pendingUnavailable}
                  error={pendingError}
                />
              </div>
            )}
          </div>
        </aside>
      </div>
    </section>
  );
}

function SectionStatus({
  section,
  has_more,
  next_cursor,
  unavailable,
  error,
}: {
  section: string;
  has_more: boolean;
  next_cursor?: string;
  unavailable: boolean;
  error: string | null;
}) {
  return (
    <div className="section-status mono small" data-section={section}>
      <span>has_more {String(has_more)}</span>
      <span>next_cursor {next_cursor ?? UNRECORDED}</span>
      <span>unavailable {String(unavailable)}</span>
      {unavailable || error ? (
        <div className="error-text" role="alert">
          {section} {unavailable ? UNAVAILABLE : 'error'}
          {error ? `: ${error}` : ''}
        </div>
      ) : null}
    </div>
  );
}

function ContextInspector({
  session,
  contextId,
  events,
  lastSeq,
  boundarySeq,
  baseSnap,
  modelSpec,
  effort,
}: {
  session: SessionRow | null;
  contextId: string;
  events: ContextEvent[];
  lastSeq: number;
  boundarySeq: number;
  baseSnap: string;
  modelSpec: ModelSpec;
  effort: Effort;
}) {
  return (
    <div className="context-inspector">
      <div className="kv-row">
        <span className="muted">context</span>
        <span className="mono" title={contextId}>
          {contextId || UNRECORDED}
        </span>
      </div>
      <div className="kv-row">
        <span className="muted">events</span>
        <span className="mono">{events.length}</span>
      </div>
      <div className="kv-row">
        <span className="muted">last seq</span>
        <span className="mono">{events.length ? lastSeq : UNRECORDED}</span>
      </div>
      <div className="kv-row">
        <span className="muted">boundary seq</span>
        <span className="mono">{boundarySeq}</span>
      </div>
      <div className="kv-row">
        <span className="muted">active turn</span>
        <span className="mono">{session?.active_turn_id ?? UNRECORDED}</span>
      </div>
      <div className="kv-row">
        <span className="muted">branch</span>
        <span className="mono">{session?.branch_id ?? UNRECORDED}</span>
      </div>
      <div className="kv-row">
        <span className="muted">provider</span>
        <span className="mono">{modelSpec.provider}</span>
      </div>
      <div className="kv-row">
        <span className="muted">endpoint</span>
        <span className="mono">{modelSpec.endpoint_id}</span>
      </div>
      <div className="kv-row">
        <span className="muted">model</span>
        <span className="mono" title={modelSpec.model_id}>
          {modelSpec.model_id}
        </span>
      </div>
      <div className="kv-row">
        <span className="muted">think_effort</span>
        <span className="mono">{effort}</span>
      </div>
      <div className="kv-row">
        <span className="muted">base snap</span>
        <span className="mono" title={baseSnap}>
          {baseSnap || UNRECORDED}
        </span>
      </div>
      <div className="kv-row">
        <span className="muted">private</span>
        <span className="mono">
          {session ? (session.tainted_private === 1 ? 'yes' : 'no') : UNRECORDED}
        </span>
      </div>
      <div className="notice notice--quiet">
        Read-tier tools run silently. Writes ask inline. Destructive or tainted egress uses the
        typed dialog and is never batched.
      </div>
    </div>
  );
}

function TicketCard({
  ticket,
  onDone,
  onError,
}: {
  ticket: Ticket;
  onDone: () => void;
  onError: (message: string) => void;
}) {
  const gateway = useGateway();
  const [busy, setBusy] = useState(false);
  const destructive = ticket.tier === 3 || ticket.is_reversible === 0;

  const decide = async (decision: 'allow_once' | 'deny') => {
    if (busy || destructive) return;
    setBusy(true);
    try {
      await gateway['approval.decide']({ ticket_id: ticket.ticket_id, decision });
      onDone();
    } catch (err) {
      onError(messageOf(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className={`card approval-preview${destructive ? ' approval-preview--hard' : ''}`}>
      <div className="card-head">
        <span className="mono">{displayToolName(ticket.op).label}</span>
        <span className={`badge tier-${tierClass(ticket.tier)}`}>tier {ticket.tier}</span>
      </div>
      <pre className="mono block-pre">{ticket.args_human}</pre>
      <span className="muted small">
        {ticket.ticket_id ?? UNRECORDED} · expires{' '}
        {typeof ticket.expires_at_ms === 'number'
          ? new Date(ticket.expires_at_ms).toLocaleTimeString()
          : UNRECORDED}
      </span>
      <TicketInspection ticket={ticket} />
      {destructive ? (
        <div className="approval-actions">
          <span className="chip chip--danger">typed dialog only</span>
          <Link className="btn btn--sm" to="/approvals">
            Review in approvals
          </Link>
        </div>
      ) : (
        <div className="approval-actions">
          <button
            className="btn btn--sm primary"
            type="button"
            disabled={busy}
            onClick={() => void decide('allow_once')}
          >
            {busy ? 'Deciding...' : 'Allow'}
          </button>
          <button
            className="btn btn--sm"
            type="button"
            disabled={busy}
            onClick={() => void decide('deny')}
          >
            Deny
          </button>
        </div>
      )}
    </div>
  );
}

function TicketField({
  name,
  value,
}: {
  name: string;
  value: string | number | boolean | null | undefined;
}) {
  return (
    <div className="inspection-field">
      <span className="inspection-key">{name}</span>
      <span className="inspection-value">
        {value === undefined || value === null ? UNRECORDED : value}
      </span>
    </div>
  );
}

function TicketJsonField({
  name,
  value,
  recorded,
}: {
  name: string;
  value: unknown;
  recorded: boolean;
}) {
  return (
    <div className="inspection-field inspection-field--json">
      <span className="inspection-key">{name}</span>
      {recorded ? (
        <pre className="inspection-pre">{canonicalJson(value)}</pre>
      ) : (
        <span>{UNRECORDED}</span>
      )}
    </div>
  );
}

function TicketInspection({ ticket }: { ticket: Ticket }) {
  const egress = ticket.egress;
  const affected = ticket.affected;
  const wp_scopes = ticket.wp_scopes;
  return (
    <details className="inspection inspection--approval">
      <summary>Inspect approval</summary>
      <TicketField name="ticket_id" value={ticket.ticket_id} />
      <TicketField name="session_id" value={ticket.session_id} />
      <TicketField name="turn_id" value={ticket.turn_id} />
      <TicketField name="op" value={ticket.op} />
      <TicketField name="display_name" value={displayToolName(ticket.op).label} />
      <TicketField name="args_human" value={ticket.args_human} />
      <div className="inspection-field inspection-field--json">
        <span className="inspection-key">args_json</span>
        {ticket.args_json === undefined || ticket.args_json === null ? (
          <span className="inspection-value">{UNRECORDED}</span>
        ) : (
          <pre className="inspection-pre args-json">{ticket.args_json}</pre>
        )}
      </div>
      <TicketField name="args_sha256" value={ticket.args_sha256} />
      <TicketField name="intent" value={ticket.intent} />
      <TicketField name="tier" value={ticket.tier} />
      <TicketField name="is_reversible" value={ticket.is_reversible} />
      <TicketField name="tainted_private" value={ticket.tainted_private} />
      <TicketField name="expires_at_ms" value={ticket.expires_at_ms} />
      <TicketField
        name="expires_at"
        value={
          typeof ticket.expires_at_ms === 'number'
            ? new Date(ticket.expires_at_ms).toISOString()
            : undefined
        }
      />
      <TicketJsonField
        name="wp_scopes"
        value={wp_scopes}
        recorded={wp_scopes !== undefined && wp_scopes !== null}
      />
      <TicketJsonField
        name="egress"
        value={egress}
        recorded={egress !== undefined && egress !== null}
      />
      {egress ? (
        <>
          <TicketField name="egress.invariant" value={egress.invariant} />
          <TicketField name="egress.payload_class" value={egress.payload_class} />
          <TicketJsonField
            name="egress.hosts"
            value={egress.hosts}
            recorded={egress.hosts !== undefined}
          />
          <TicketField name="egress.access_mode" value={egress.access_mode} />
          <TicketField name="egress.typed_token" value={egress.typed_token} />
        </>
      ) : (
        <>
          <TicketField name="egress.invariant" value={undefined} />
          <TicketField name="egress.payload_class" value={undefined} />
          <TicketField name="egress.hosts" value={undefined} />
          <TicketField name="egress.access_mode" value={undefined} />
          <TicketField name="egress.typed_token" value={undefined} />
        </>
      )}
      <TicketJsonField
        name="affected"
        value={affected}
        recorded={affected !== undefined && affected !== null}
      />
      <TicketField name="provenance" value={undefined} />
      <TicketField name="model" value={undefined} />
      <TicketField name="preset" value={undefined} />
      <TicketField name="auth_correlation" value={undefined} />
      <TicketJsonField name="raw canonical JSON" value={ticket} recorded={true} />
    </details>
  );
}

function isProvider(value: string): value is ProviderId {
  return PROVIDERS.some((provider) => provider.id === value);
}

function isEffort(value: string): value is Effort {
  return (EFFORTS as string[]).includes(value);
}

function endpointFor(provider: ProviderId): string {
  return PROVIDERS.find((entry) => entry.id === provider)?.endpoint ?? 'ep_local';
}

function modelOptions(provider: string): string[] {
  return isProvider(provider) ? MODEL_CATALOG[provider] : MODEL_CATALOG.ollama;
}

function effortOf(spec: ModelSpec): Effort {
  const candidate = spec.reasoning_config?.effort;
  return typeof candidate === 'string' && isEffort(candidate) ? candidate : 'medium';
}

function normalizeSpec(spec: ModelSpec | null | undefined): ModelSpec {
  const provider = spec && isProvider(spec.provider) ? spec.provider : 'ollama';
  const models = MODEL_CATALOG[provider];
  const model_id = spec && models.includes(spec.model_id) ? spec.model_id : models[0];
  const effort = spec ? effortOf(spec) : 'medium';
  return {
    provider,
    endpoint_id: endpointFor(provider),
    model_id,
    reasoning_config: { ...(spec?.reasoning_config ?? {}), effort },
  };
}

function specEquals(a: ModelSpec, b: ModelSpec): boolean {
  return a.provider === b.provider && a.model_id === b.model_id && effortOf(a) === effortOf(b);
}

function tierClass(tier: number): string {
  if (tier === 3) return 'destructive';
  if (tier === 0) return 'read';
  return 'write';
}

function messageOf(err: unknown): string {
  if (err instanceof Error) return err.message;
  return 'unknown error';
}
