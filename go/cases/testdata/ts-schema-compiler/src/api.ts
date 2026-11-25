import { compile, compileAll } from "./compiler.mjs";
import type { Compiler } from "./compiler.d.mts";

export const compiler: Compiler = { compile, compileAll };
export const compileSchema = compiler.compile;
export const compileSchemas = compiler.compileAll;
