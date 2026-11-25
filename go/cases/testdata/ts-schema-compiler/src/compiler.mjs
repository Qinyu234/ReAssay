import { createCompiled } from "./compiled_schema.mjs";
import { DslError } from "./errors.mjs";
import { Parser } from "./parser.mjs";
import { checkSchemas } from "./schema_checker.mjs";
import { tokenize } from "./tokenizer.mjs";

export { DslError } from "./errors.mjs";

export function compileAll(source) {
  const schemas = compileProgram(source);
  const compiled = new Map();
  for (const [name, schema] of schemas) {
    compiled.set(name, createCompiled(name, schema, schemas));
  }
  return compiled;
}

export function compile(source) {
  const schemas = compileAll(source);
  if (schemas.size !== 1) {
    throw new DslError(
      "compile expects exactly one schema; use compileAll for multiple schemas",
    );
  }
  return schemas.values().next().value;
}

function compileProgram(source) {
  const schemas = new Parser(tokenize(source)).parse();
  if (schemas.length === 0) {
    throw new DslError("schema source is empty");
  }
  checkSchemas(schemas);
  return new Map(schemas.map((schema) => [schema.name, schema]));
}
