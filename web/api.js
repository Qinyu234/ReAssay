export class ApiError extends Error {
    constructor(code, message, status, ambiguous = false) {
        super(message);
        this.name = "ApiError";
        this.code = code;
        this.status = status;
        this.ambiguous = ambiguous;
    }
}
export function localError(code, message) {
    return new ApiError(code, message, 0, false);
}
export function asApiError(value) {
    if (value instanceof ApiError) {
        return value;
    }
    return new ApiError("internal", "The request could not be completed.", 0, false);
}
function isRecord(value) {
    return typeof value === "object" && value !== null && !Array.isArray(value);
}
function readToken() {
    const meta = document.querySelector('meta[name="reassay-token"]');
    return meta ? meta.content : "";
}
const token = readToken();
const placeholder = "__REASSAY_TOKEN__";
export function hasToken() {
    return token.length > 0 && token !== placeholder;
}
function errorEnvelope(value, status) {
    if (!isRecord(value) || !isRecord(value.error)) {
        return new ApiError("invalid_response", `The server returned an invalid error envelope with status ${status}.`, status, status >= 500 || status === 408);
    }
    const code = value.error.code;
    const message = value.error.message;
    if (typeof code !== "string" || code.trim() === "" || typeof message !== "string" || message.trim() === "") {
        return new ApiError("invalid_response", `The server returned an invalid error envelope with status ${status}.`, status, status >= 500 || status === 408);
    }
    return new ApiError(code, message, status, status === 0 || status === 408 || status >= 500);
}
function protocolError() {
    return new ApiError("invalid_response", "The server returned malformed JSON or data.", 0, false);
}
export async function request(path, options, decode) {
    if (!path.startsWith("/api/") || path.includes("://") || path.includes("\\")) {
        throw localError("invalid_input", "Only same-origin API paths are allowed.");
    }
    if (!hasToken()) {
        throw new ApiError("unauthorized", "The local token is unavailable. Reload this page from the local server.", 401);
    }
    const method = options.method || "GET";
    const headers = { Authorization: `Bearer ${token}` };
    let body;
    if (options.body !== undefined) {
        headers["Content-Type"] = "application/json";
        body = JSON.stringify(options.body);
    }
    let response;
    try {
        response = await fetch(path, { method, headers, body, cache: "no-store", credentials: "same-origin" });
    }
    catch {
        throw new ApiError("network", "The local server is unavailable. The request outcome is unknown; no retry was attempted.", 0, true);
    }
    let text;
    try {
        text = await response.text();
    }
    catch {
        throw new ApiError("network", "The server response could not be read. The request outcome is unknown; no retry was attempted.", 0, true);
    }
    let data = null;
    if (text !== "") {
        try {
            const parsed = JSON.parse(text);
            data = parsed;
        }
        catch {
            if (!response.ok) {
                throw new ApiError("invalid_response", `The server returned a non-JSON error with status ${response.status}.`, response.status, response.status >= 500 || response.status === 408);
            }
            throw protocolError();
        }
    }
    if (!response.ok) {
        throw errorEnvelope(data, response.status);
    }
    if (text === "") {
        throw protocolError();
    }
    try {
        return decode(data);
    }
    catch (error) {
        if (error instanceof ApiError) {
            throw error;
        }
        throw protocolError();
    }
}
