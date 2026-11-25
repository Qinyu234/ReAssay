import { DslError } from "./errors.mjs";
import { numericConstraints, stringConstraints } from "./dsl_types.mjs";
import { checkConstraints, validateType } from "./validator.mjs";

export function checkFieldConstraints(schema, field, byName) {
  const path = `${schema.name}.${field.name}`;
  const { constraints } = field;
  checkRange(constraints, path);
  if (
    Object.keys(constraints).some((key) => numericConstraints.has(key)) &&
    !isNumericType(field.type)
  ) {
    throw new DslError(
      `${path} uses a numeric constraint on a non-numeric type`,
    );
  }
  if (
    Object.keys(constraints).some((key) => stringConstraints.has(key)) &&
    field.type !== "string"
  ) {
    throw new DslError(`${path} uses a string constraint on a non-string type`);
  }
  if (constraints.pattern !== undefined) {
    try {
      new RegExp(constraints.pattern);
    } catch {
      throw new DslError(`${path} has an invalid pattern`);
    }
  }
  checkDefault(schema, field, byName);
}

function checkRange(constraints, path) {
  if (
    constraints.min !== undefined &&
    constraints.max !== undefined &&
    constraints.min > constraints.max
  ) {
    throw new DslError(`${path} has min greater than max`);
  }
  if (
    constraints.minLength !== undefined &&
    constraints.maxLength !== undefined &&
    constraints.minLength > constraints.maxLength
  ) {
    throw new DslError(`${path} has minLength greater than maxLength`);
  }
}

function isNumericType(type) {
  return type === "number" || type === "integer";
}

function checkDefault(schema, field, byName) {
  if (!Object.hasOwn(field, "defaultValue")) {
    return;
  }
  const path = `${schema.name}.${field.name}.default`;
  const issues = [];
  validateType(field.defaultValue, field.type, byName, path, issues);
  checkConstraints(field.defaultValue, field, path, issues);
  if (issues.length > 0) {
    throw new DslError(issues[0].message);
  }
}
