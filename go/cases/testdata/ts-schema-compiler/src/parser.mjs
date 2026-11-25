import { DslError } from "./errors.mjs";
import { parseSchema } from "./schema_parser.mjs";

export class Parser {
  constructor(tokens) {
    this.tokens = tokens;
    this.index = 0;
  }

  peek() {
    return this.tokens[this.index];
  }

  take(kind, value) {
    const token = this.peek();
    if (token.kind !== kind || (value !== undefined && token.value !== value)) {
      const expected = value === undefined ? kind : `${kind} ${value}`;
      throw new DslError(
        `expected ${expected}, got ${token.value || token.kind}`,
        token,
      );
    }
    this.index += 1;
    return token;
  }

  identifier() {
    return this.take("identifier").value;
  }

  parse() {
    const schemas = [];
    const names = new Set();
    while (this.peek().kind !== "eof") {
      schemas.push(parseSchema(this, names));
    }
    return schemas;
  }
}
