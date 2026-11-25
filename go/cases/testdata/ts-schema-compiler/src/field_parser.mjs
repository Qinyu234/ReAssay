import { DslError } from "./errors.mjs";
import { numericConstraints, stringConstraints } from "./dsl_types.mjs";
import { parseLiteral, parseType } from "./parser_values.mjs";

export function parseField(parser, schema, fieldNames) {
  const type = parseType(parser);
  const optional =
    parser.peek().kind === "symbol" && parser.peek().value === "?";
  if (optional) {
    parser.index += 1;
  }
  const name = parser.identifier();
  if (fieldNames.has(name)) {
    throw new DslError(`duplicate field ${schema}.${name}`, parser.peek());
  }
  fieldNames.add(name);
  const modifiers = parseModifiers(parser);
  modifiers.optional = modifiers.optional || optional;
  if (modifiers.optional && modifiers.required) {
    throw new DslError(
      `field ${schema}.${name} cannot be optional and required`,
      parser.peek(),
    );
  }
  return {
    name,
    type,
    optional: modifiers.optional,
    required:
      modifiers.required || (!modifiers.optional && !modifiers.hasDefault),
    constraints: modifiers.constraints,
    ...(modifiers.hasDefault ? { defaultValue: modifiers.defaultValue } : {}),
  };
}

function parseModifiers(parser) {
  const state = {
    optional: false,
    required: false,
    constraints: {},
    hasDefault: false,
  };
  while (parser.peek().kind === "identifier") {
    const keyword = parser.peek().value;
    if (keyword === "required") {
      parser.index += 1;
      state.required = true;
    } else if (keyword === "default") {
      parser.index += 1;
      parser.take("symbol", "=");
      state.defaultValue = parseLiteral(parser);
      state.hasDefault = true;
    } else if (
      numericConstraints.has(keyword) ||
      stringConstraints.has(keyword)
    ) {
      parser.index += 1;
      parser.take("symbol", "=");
      state.constraints[keyword] = readConstraint(parser, keyword);
    } else {
      break;
    }
  }
  return state;
}

function readConstraint(parser, keyword) {
  return keyword === "pattern"
    ? parser.take("string").value
    : parser.take("number").value;
}
