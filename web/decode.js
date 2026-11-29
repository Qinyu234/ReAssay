import { localError } from "./api.js";
export function isRecord(value) {
    return typeof value === "object" && value !== null && !Array.isArray(value);
}
export function jsonValue(value) {
    if (value === null || typeof value === "string" || typeof value === "boolean") {
        return value;
    }
    if (typeof value === "number" && Number.isFinite(value)) {
        return value;
    }
    if (Array.isArray(value)) {
        return value.map(jsonValue);
    }
    if (isRecord(value)) {
        return Object.fromEntries(Object.keys(value).map((key) => [key, jsonValue(value[key])]));
    }
    throw localError("invalid_response", "The server returned a non-JSON value.");
}
export function stringValue(value, field, allowEmpty = true) {
    if (typeof value !== "string" || (!allowEmpty && value === "")) {
        throw localError("invalid_response", `The server returned an invalid ${field}.`);
    }
    return value;
}
export function optionalString(value, field) {
    return value === undefined || value === null ? "" : stringValue(value, field);
}
export function integer(value, field, minimum = 0) {
    if (typeof value !== "number" || !Number.isSafeInteger(value) || value < minimum) {
        throw localError("invalid_response", `The server returned an invalid ${field}.`);
    }
    return value;
}
export function optionalInteger(value, field) {
    return value === undefined || value === null ? null : integer(value, field);
}
export function booleanValue(value, field) {
    if (typeof value !== "boolean") {
        throw localError("invalid_response", `The server returned an invalid ${field}.`);
    }
    return value;
}
export function timestamp(value) {
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned an invalid timestamp.");
    }
    return {
        wall_ms: integer(value.wall_ms, "timestamp wall_ms"),
        counter: integer(value.counter, "timestamp counter"),
        node: stringValue(value.node, "timestamp node", false)
    };
}
export function optionalTimestamp(value) {
    return value === undefined || value === null ? null : timestamp(value);
}
export function failure(value) {
    if (value === undefined || value === null) {
        return null;
    }
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned invalid failure evidence.");
    }
    return {
        code: stringValue(value.code, "failure code", false),
        message: stringValue(value.message, "failure message")
    };
}
export function items(value, decode) {
    if (!isRecord(value) || !Array.isArray(value.items)) {
        throw localError("invalid_response", "The server returned an invalid item envelope.");
    }
    return value.items.map(decode);
}
export function decodeWorkspace(value) {
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned an invalid workspace.");
    }
    return {
        id: stringValue(value.id, "workspace id", false),
        name: stringValue(value.name, "workspace name", false),
        root: stringValue(value.root, "workspace root", false),
        registered_at: timestamp(value.registered_at)
    };
}
export function decodeProject(value) {
    if (!isRecord(value) || !Array.isArray(value.workspace_ids)) {
        throw localError("invalid_response", "The server returned an invalid project.");
    }
    return {
        id: stringValue(value.id, "project id", false),
        name: stringValue(value.name, "project name", false),
        description: optionalString(value.description, "project description"),
        workspace_ids: value.workspace_ids.map((id) => stringValue(id, "project workspace id", false)),
        created_at: timestamp(value.created_at),
        updated_at: timestamp(value.updated_at)
    };
}
function pathState(value) {
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned invalid path evidence.");
    }
    return {
        exists: booleanValue(value.exists, "path existence"),
        kind: stringValue(value.kind, "path kind", false),
        size: integer(value.size, "path size"),
        mode: integer(value.mode, "path mode"),
        sha256: optionalString(value.sha256, "path digest")
    };
}
function inverse(value) {
    if (value === undefined || value === null) {
        return null;
    }
    if (!isRecord(value)) {
        throw localError("invalid_response", "The server returned invalid inverse evidence.");
    }
    return {
        kind: stringValue(value.kind, "inverse kind", false),
        backup: optionalString(value.backup, "inverse backup"),
        before: pathState(value.before),
        after: pathState(value.after),
        source_path: optionalString(value.source_path, "inverse source path"),
        target_path: optionalString(value.target_path, "inverse target path"),
        previous_len: value.previous_len === undefined ? 0 : integer(value.previous_len, "inverse previous length")
    };
}
function atom(value) {
    if (!isRecord(value) || !Array.isArray(value.paths)) {
        throw localError("invalid_response", "The server returned an invalid atom.");
    }
    return {
        id: stringValue(value.id, "atom id", false),
        kind: stringValue(value.kind, "atom kind", false),
        stage_index: integer(value.stage_index, "atom stage index"),
        paths: value.paths.map((path) => stringValue(path, "atom path", false)),
        status: stringValue(value.status, "atom status", false),
        started_at: optionalTimestamp(value.started_at),
        prepared_at: optionalTimestamp(value.prepared_at),
        finished_at: optionalTimestamp(value.finished_at),
        inverse: inverse(value.inverse),
        result: value.result === undefined ? null : jsonValue(value.result),
        failure: failure(value.failure)
    };
}
function stage(value) {
    if (!isRecord(value) || !Array.isArray(value.atoms)) {
        throw localError("invalid_response", "The server returned an invalid stage.");
    }
    return {
        index: integer(value.index, "stage index"),
        raw: stringValue(value.raw, "stage source"),
        command: stringValue(value.command, "stage command", false),
        status: stringValue(value.status, "stage status", false),
        atoms: value.atoms.map(atom),
        failure: failure(value.failure)
    };
}
export function decodeOperation(value) {
    if (!isRecord(value) || !Array.isArray(value.stages)) {
        throw localError("invalid_response", "The server returned an invalid operation.");
    }
    return {
        id: stringValue(value.id, "operation id", false),
        workspace_id: stringValue(value.workspace_id, "operation workspace id", false),
        source: stringValue(value.source, "operation source"),
        sequence: integer(value.sequence, "operation sequence"),
        status: stringValue(value.status, "operation status", false),
        started_at: timestamp(value.started_at),
        finished_at: optionalTimestamp(value.finished_at),
        stages: value.stages.map(stage),
        undone_by: optionalString(value.undone_by, "undone by"),
        undo_of: optionalString(value.undo_of, "undo of")
    };
}
