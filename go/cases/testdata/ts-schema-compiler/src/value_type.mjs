import { checkConstraints } from "./constraints.mjs";

export function validateType(value, type, schemas, path, issues) {
  if (typeof type === "string") {
    if (!matchesPrimitive(value, type)) {
      issues.push({ path, message: `expected ${type}` });
    }
    return;
  }
  if (type.array) {
    validateArray(value, type.array, schemas, path, issues);
    return;
  }
  validateObject(value, type.schema, schemas, path, issues);
}

function matchesPrimitive(value, type) {
  return (
    (type === "string" && typeof value === "string") ||
    (type === "number" &&
      typeof value === "number" &&
      Number.isFinite(value)) ||
    (type === "integer" &&
      typeof value === "number" &&
      Number.isInteger(value)) ||
    (type === "boolean" && typeof value === "boolean")
  );
}

function validateArray(value, element, schemas, path, issues) {
  if (!Array.isArray(value)) {
    issues.push({ path, message: "expected array" });
    return;
  }
  value.forEach((item, index) =>
    validateType(item, element, schemas, `${path}[${index}]`, issues),
  );
}

function validateObject(value, name, schemas, path, issues) {
  if (!isObject(value)) {
    issues.push({ path, message: `expected ${name} object` });
    return;
  }
  validateKeys(value, schemas.get(name), path, issues);
  for (const field of schemas.get(name).fields) {
    validateField(value, field, schemas, `${path}.${field.name}`, issues);
  }
}

function isObject(value) {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function validateKeys(value, schema, path, issues) {
  const allowed = new Set(schema.fields.map((field) => field.name));
  for (const key of Object.keys(value).sort()) {
    if (!allowed.has(key)) {
      issues.push({ path: `${path}.${key}`, message: "unknown field" });
    }
  }
}

function validateField(value, field, schemas, path, issues) {
  if (!Object.hasOwn(value, field.name) || value[field.name] === undefined) {
    if (field.required) {
      issues.push({ path, message: "required field is missing" });
    }
    return;
  }
  validateType(value[field.name], field.type, schemas, path, issues);
  checkConstraints(value[field.name], field, path, issues);
}
