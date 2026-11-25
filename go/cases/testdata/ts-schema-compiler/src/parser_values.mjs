import { DslError } from "./errors.mjs";
import { primitives } from "./dsl_types.mjs";

export function parseType(parser) {
  const name = parser.identifier();
  if (primitives.has(name)) {
    return name;
  }
  if (name === "list") {
    parser.take("symbol", "<");
    const element = parseType(parser);
    parser.take("symbol", ">");
    return { array: element };
  }
  return { schema: name };
}

export function parseLiteral(parser) {
  const token = parser.peek();
  if (token.kind === "string" || token.kind === "number") {
    parser.index += 1;
    return token.value;
  }
  if (
    token.kind === "identifier" &&
    ["true", "false", "null"].includes(token.value)
  ) {
    parser.index += 1;
    return token.value === "null" ? null : token.value === "true";
  }
  throw new DslError("expected a literal default", token);
}
