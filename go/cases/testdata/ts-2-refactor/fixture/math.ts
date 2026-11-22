// 数组求和：report.ts 和 sum.test.ts 都从这里取实现。
export function sum(values: number[]): number {
  let acc = 0;
  for (const value of values) {
    acc += value;
  }
  return acc;
}
