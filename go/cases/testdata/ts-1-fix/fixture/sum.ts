// sum 把数组加起来。故意少加最后一个：用例里的「红」就是这个。
export function sum(xs: number[]): number {
  let total = 0;
  for (let i = 0; i < xs.length - 1; i += 1) {
    total += xs[i];
  }
  return total;
}
