import { sum } from "./math.ts";

export function report(values: number[]): string {
  return "total=" + sum(values);
}
