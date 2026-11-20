// 每日清结算：去重 → 剔无效单 → 按商户聚合 → 阶梯费率 → 整数半数进位。
// 纯 JS（无类型）：写起来最短，代价是字段拼错要到运行时才炸。
const fs = require("node:fs");

const TIERS = [
  [50000, 250],
  [100000, 200],
];

function rateBp(gmv) {
  for (const [cap, bp] of TIERS) {
    if (gmv < cap) return bp;
  }
  return 150;
}

function fee(gmv) {
  return Math.trunc((gmv * rateBp(gmv) + 5000) / 10000);
}

function main(path) {
  const lines = fs
    .readFileSync(path, "utf8")
    .split("\n")
    .map((line) => line.trim())
    .filter((line) => line !== "");

  const seen = new Set();
  const gmv = new Map();
  const rejects = { dup: 0, sign: 0, zero: 0 };
  let settled = 0;

  const rows = lines.slice(1).map((line) => {
    const [orderId, merchant, amount, kind] = line.split(",");
    return { orderId, merchant, amount: Number(amount), kind };
  });

  for (const row of rows) {
    if (seen.has(row.orderId)) {
      rejects.dup += 1;
      continue;
    }
    seen.add(row.orderId);
    if (row.amount === 0) {
      rejects.zero += 1;
      continue;
    }
    if ((row.kind === "refund") !== (row.amount < 0)) {
      rejects.sign += 1;
      continue;
    }
    gmv.set(row.merchant, (gmv.get(row.merchant) ?? 0) + row.amount);
    settled += 1;
  }

  console.log(
    `merchants=${gmv.size} orders=${rows.length} settled=${settled} rejected=${rows.length - settled}`,
  );

  let total = 0;
  let totalFee = 0;
  for (const merchant of [...gmv.keys()].sort()) {
    const gross = gmv.get(merchant);
    const cut = fee(gross);
    total += gross;
    totalFee += cut;
    console.log(`${merchant} gmv=${gross} fee=${cut} net=${gross - cut}`);
  }
  console.log(`total gmv=${total} fee=${totalFee} net=${total - totalFee}`);

  const tail = Object.entries(rejects)
    .filter(([, count]) => count > 0)
    .sort(([left], [right]) => left.localeCompare(right))
    .map(([name, count]) => `${name}=${count}`)
    .join(" ");
  console.log(`reject ${tail}`);
}

main(process.argv[2]);
