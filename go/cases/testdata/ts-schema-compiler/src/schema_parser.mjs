import { DslError } from "./errors.mjs";
import { parseField } from "./field_parser.mjs";

export function parseSchema(parser, names) {
  parser.take("identifier", "schema");
  const name = parser.identifier();
  if (names.has(name)) {
    throw new DslError(`duplicate schema ${name}`, parser.peek());
  }
  names.add(name);
  parser.take("symbol", "{");
  const fields = [];
  const fieldNames = new Set();
  while (!atCloseBrace(parser)) {
    fields.push(parseField(parser, name, fieldNames));
  }
  parser.take("symbol", "}");
  return { name, fields };
}

function atCloseBrace(parser) {
  const token = parser.peek();
  return token.kind === "symbol" && token.value === "}";
}
