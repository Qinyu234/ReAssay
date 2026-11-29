import { localError } from "./api.js";
import { integer, isRecord, jsonValue, optionalString, optionalTimestamp, stringValue, timestamp } from "./decode.js";
function payloadText(value, key, required = false) {
    const item = value[key];
    if (item === undefined || item === null) {
        if (required) {
            throw localError("invalid_response", `The server returned invalid ${key} evidence.`);
        }
        return "";
    }
    return stringValue(item, `event ${key}`, true);
}
function payloadNumber(value, key, required = false, minimum = 0) {
    const item = value[key];
    if (item === undefined || item === null) {
        if (required) {
            throw localError("invalid_response", `The server returned invalid ${key} evidence.`);
        }
        return 0;
    }
    return integer(item, `event ${key}`, minimum);
}
export function decodePayload(value, kind) {
    const empty = {
        raw: value,
        valid: isRecord(value),
        id: "",
        seq: 0,
        title: "",
        project_id: "",
        workspace_id: "",
        content: "",
        turn_id: "",
        key_hash: "",
        request_hash: "",
        boundary_seq: 0,
        configuration_id: "",
        configuration_revision: 0,
        outcome: "",
        stage: "",
        code: "",
        message: "",
        tool_call_id: "",
        name: "",
        arguments: "",
        operation_id: ""
    };
    if (!isRecord(value)) {
        if (["message.user", "message.assistant", "note", "context", "turn.started", "turn.responded", "turn.failed", "tool.call", "tool.result", "workspace.operation"].includes(kind)) {
            throw localError("invalid_response", `The server returned a non-object payload for ${kind}.`);
        }
        return empty;
    }
    const decoded = {
        ...empty,
        id: payloadText(value, "id"),
        seq: payloadNumber(value, "seq"),
        title: payloadText(value, "title"),
        project_id: payloadText(value, "project_id"),
        workspace_id: payloadText(value, "workspace_id"),
        content: payloadText(value, "content"),
        turn_id: payloadText(value, "turn_id"),
        key_hash: payloadText(value, "key_hash"),
        request_hash: payloadText(value, "request_hash"),
        boundary_seq: payloadNumber(value, "boundary_seq"),
        configuration_id: payloadText(value, "configuration_id"),
        configuration_revision: payloadNumber(value, "configuration_revision"),
        outcome: payloadText(value, "outcome"),
        stage: payloadText(value, "stage"),
        code: payloadText(value, "code"),
        message: payloadText(value, "message"),
        tool_call_id: payloadText(value, "tool_call_id"),
        name: payloadText(value, "name"),
        arguments: payloadText(value, "arguments"),
        operation_id: payloadText(value, "operation_id")
    };
    if (["message.user", "message.assistant", "note", "context", "tool.result"].includes(kind)) {
        payloadText(value, "content", true);
    }
    if (kind === "turn.started") {
        payloadNumber(value, "boundary_seq", true, 1);
        if (!payloadText(value, "configuration_id", true)) {
            throw localError("invalid_response", "The server returned an empty turn configuration ID.");
        }
        payloadNumber(value, "configuration_revision", true, 1);
    }
    if (kind === "turn.responded" && payloadText(value, "outcome", true) !== "responded") {
        throw localError("invalid_response", "The server returned an invalid responded outcome.");
    }
    if (kind === "turn.failed") {
        payloadText(value, "stage", true);
        payloadText(value, "outcome", true);
        if (!payloadText(value, "code", true)) {
            throw localError("invalid_response", "The server returned an empty turn failure code.");
        }
        payloadText(value, "message", true);
    }
    if (kind === "tool.call") {
        if (!payloadText(value, "tool_call_id", true) || !payloadText(value, "name", true)) {
            throw localError("invalid_response", "The server returned empty tool call identity evidence.");
        }
        payloadText(value, "arguments", true);
    }
    if (kind === "workspace.operation" && !payloadText(value, "operation_id", true)) {
        throw localError("invalid_response", "The server returned an empty workspace operation reference.");
    }
    return decoded;
}
export function decodeSession(value) {
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned an invalid session.");
    }
    return {
        id: stringValue(value.id, "session id", false),
        title: stringValue(value.title, "session title", false),
        project_id: optionalString(value.project_id, "session project"),
        workspace_id: optionalString(value.workspace_id, "session workspace"),
        state: stringValue(value.state, "session state", false),
        next_seq: integer(value.next_seq, "session next sequence", 1),
        created_at: timestamp(value.created_at),
        archived_at: optionalTimestamp(value.archived_at)
    };
}
export function decodeEvent(value) {
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned an invalid event.");
    }
    const kind = stringValue(value.kind, "event kind", false);
    const payload = jsonValue(value.payload);
    decodePayload(payload, kind);
    return {
        id: stringValue(value.id, "event id", false),
        session_id: stringValue(value.session_id, "event session id", false),
        seq: integer(value.seq, "event sequence", 1),
        turn_id: optionalString(value.turn_id, "event turn id"),
        kind,
        timestamp: timestamp(value.timestamp),
        payload
    };
}
export function decodeSessionView(value) {
    if (!isRecord(value) || !Array.isArray(value.events)) {
        throw localError("invalid_response", "The server returned an invalid session view.");
    }
    return { session: decodeSession(value), events: value.events.map(decodeEvent) };
}
export function decodeMatch(value) {
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned an invalid grep match.");
    }
    return {
        event: decodeEvent(value.event),
        excerpt: stringValue(value.excerpt, "grep excerpt")
    };
}
function turnFailure(value) {
    if (value === undefined || value === null) {
        return null;
    }
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned invalid turn failure evidence.");
    }
    return {
        stage: stringValue(value.stage, "turn failure stage", false),
        outcome: stringValue(value.outcome, "turn failure outcome", false),
        code: stringValue(value.code, "turn failure code", false),
        message: stringValue(value.message, "turn failure message")
    };
}
export function decodeTurn(value) {
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned an invalid turn.");
    }
    return {
        id: stringValue(value.id, "turn id", false),
        session_id: stringValue(value.session_id, "turn session id", false),
        idempotency_key_hash: stringValue(value.idempotency_key_hash, "turn key hash", false),
        request_hash: stringValue(value.request_hash, "turn request hash", false),
        boundary_seq: integer(value.boundary_seq, "turn boundary", 1),
        configuration_id: stringValue(value.configuration_id, "turn configuration", false),
        configuration_revision: integer(value.configuration_revision, "turn configuration revision", 1),
        workspace_id: optionalString(value.workspace_id, "turn workspace"),
        status: stringValue(value.status, "turn status", false),
        started_at: timestamp(value.started_at),
        finished_at: optionalTimestamp(value.finished_at),
        failure: turnFailure(value.failure)
    };
}
