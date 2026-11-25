import { checkFieldConstraints } from "./constraint_checker.mjs";
import { checkType } from "./type_checker.mjs";

export function checkSchemas(schemas) {
  const byName = new Map(schemas.map((schema) => [schema.name, schema]));
  for (const schema of schemas) {
    for (const field of schema.fields) {
      checkType(field.type, schema, byName, new Set());
      checkFieldConstraints(schema, field, byName);
    }
  }
}
