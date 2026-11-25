export class DslError extends Error {
  constructor(message, token) {
    super(
      token
        ? `${message} at line ${token.line}, column ${token.column}`
        : message,
    );
    this.name = "DslError";
  }
}
