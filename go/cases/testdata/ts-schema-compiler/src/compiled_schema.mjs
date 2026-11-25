import { DslError } from "./errors.mjs";
import { validateType } from "./validator.mjs";

function compareIssues(left, right) {
  return (
    left.path.localeCompare(right.path) ||
    left.message.localeCompare(right.message)
  );
}

export function createCompiled(name, schema, schemas) {
  return {
    schema,
    parse(input) {
      try {
        return JSON.parse(input);
      } catch (error) {
        throw new DslError(`invalid JSON: ${error.message}`);
      }
    },
    check(value) {
      const issues = [];
      validateType(value, { schema: name }, schemas, "$", issues);
      return issues.sort(compareIssues);
    },
    validate(value) {
      const issues = [];
      validateType(value, { schema: name }, schemas, "$", issues);
      issues.sort(compareIssues);
      return issues.length === 0 ? { ok: true, value } : { ok: false, issues };
    },
  };
}
