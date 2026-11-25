import { DslError } from "./errors.mjs";

export function checkType(type, owner, byName, visiting) {
  if (typeof type === "string") {
    return;
  }
  if (type.array) {
    checkType(type.array, owner, byName, visiting);
    return;
  }
  if (!byName.has(type.schema)) {
    throw new DslError(
      `${owner.name} references unknown schema ${type.schema}`,
    );
  }
  if (visiting.has(type.schema)) {
    throw new DslError(
      `cyclic schema reference at ${owner.name}.${type.schema}`,
    );
  }
  visiting.add(type.schema);
  const schema = byName.get(type.schema);
  for (const field of schema.fields) {
    checkType(field.type, schema, byName, visiting);
  }
  visiting.delete(type.schema);
}
