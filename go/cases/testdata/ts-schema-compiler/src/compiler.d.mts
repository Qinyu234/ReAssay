export type PrimitiveType = "string" | "number" | "integer" | "boolean";
export type FieldType =
  | PrimitiveType
  | { schema: string }
  | { array: FieldType };
export type Literal = string | number | boolean | null;
export type Field = {
  name: string;
  type: FieldType;
  optional: boolean;
  required: boolean;
  constraints: {
    min?: number;
    max?: number;
    minLength?: number;
    maxLength?: number;
    pattern?: string;
  };
  defaultValue?: Literal;
};
export type Schema = { name: string; fields: Field[] };
export type Issue = { path: string; message: string };
export type ValidationResult =
  | { ok: true; value: unknown }
  | { ok: false; issues: Issue[] };
export type CompiledSchema = {
  schema: Schema;
  parse(input: string): unknown;
  check(value: unknown): Issue[];
  validate(value: unknown): ValidationResult;
};
export type Compiler = {
  compile(source: string): CompiledSchema;
  compileAll(source: string): Map<string, CompiledSchema>;
};
