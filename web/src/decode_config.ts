import { localError } from "./api.js";
import { booleanValue, integer, isRecord, optionalInteger, optionalString, stringValue, timestamp } from "./decode.js";
import type { Configuration, ProviderSettings, Revision, ToolPolicy } from "./globals.js";

function optionalNumber(value: unknown, field: string): number | null {
  if (value === undefined || value === null) {
    return null;
  }
  if (typeof value !== "number" || !Number.isFinite(value)) {
    throw localError("invalid_response", `The server returned an invalid ${field}.`);
  }
  return value;
}

function provider(value: unknown): ProviderSettings {
  if (!isRecord(value)) {
    throw localError("invalid_response", "The server returned invalid provider settings.");
  }
  return {
    provider: stringValue(value.provider, "provider", false),
    base_url: optionalString(value.base_url, "provider base URL"),
    model: optionalString(value.model, "provider model"),
    api_key_env: optionalString(value.api_key_env, "provider key environment name"),
    temperature: optionalNumber(value.temperature, "provider temperature"),
    max_tokens: optionalInteger(value.max_tokens, "provider maximum tokens")
  };
}

function tools(value: unknown): ToolPolicy {
  if (!isRecord(value)) {
    throw localError("invalid_response", "The server returned invalid tool policy.");
  }
  return {
    allow_workspace_tools: booleanValue(value.allow_workspace_tools, "workspace tool policy"),
    max_tool_rounds: integer(value.max_tool_rounds, "maximum tool rounds")
  };
}

function extensions(value: unknown): { [key: string]: string } {
  if (value === undefined || value === null) {
    return {};
  }
  if (!isRecord(value)) {
    throw localError("invalid_response", "The server returned invalid extension settings.");
  }
  return Object.fromEntries(Object.entries(value).map(([key, item]): [string, string] => [key, stringValue(item, "extension value")]));
}

function revision(value: unknown): Revision {
  if (!isRecord(value)) {
    throw localError("invalid_response", "The server returned an invalid configuration revision.");
  }
  return {
    number: integer(value.number, "configuration revision", 1),
    system_prompt: optionalString(value.system_prompt, "system prompt"),
    provider: provider(value.provider),
    tools: tools(value.tools),
    extensions: extensions(value.extensions),
    created_at: timestamp(value.created_at)
  };
}

export function decodeConfiguration(value: unknown): Configuration {
  if (!isRecord(value) || !Array.isArray(value.revisions)) {
    throw localError("invalid_response", "The server returned an invalid configuration.");
  }
  return {
    id: stringValue(value.id, "configuration id", false),
    name: stringValue(value.name, "configuration name", false),
    created_at: timestamp(value.created_at),
    revisions: value.revisions.map(revision)
  };
}
