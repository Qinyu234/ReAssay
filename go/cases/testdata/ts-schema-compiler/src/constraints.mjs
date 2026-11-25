export function checkConstraints(value, field, path, issues) {
  const { constraints } = field;
  if (typeof value === "number") {
    checkNumber(value, constraints, path, issues);
  }
  if (typeof value === "string") {
    checkString(value, constraints, path, issues);
  }
}

function checkNumber(value, constraints, path, issues) {
  if (constraints.min !== undefined && value < constraints.min) {
    issues.push({ path, message: `must be at least ${constraints.min}` });
  }
  if (constraints.max !== undefined && value > constraints.max) {
    issues.push({ path, message: `must be at most ${constraints.max}` });
  }
}

function checkString(value, constraints, path, issues) {
  if (
    constraints.minLength !== undefined &&
    value.length < constraints.minLength
  ) {
    issues.push({
      path,
      message: `must contain at least ${constraints.minLength} characters`,
    });
  }
  if (
    constraints.maxLength !== undefined &&
    value.length > constraints.maxLength
  ) {
    issues.push({
      path,
      message: `must contain at most ${constraints.maxLength} characters`,
    });
  }
  if (
    constraints.pattern !== undefined &&
    !new RegExp(constraints.pattern).test(value)
  ) {
    issues.push({ path, message: `must match ${constraints.pattern}` });
  }
}
