"""每日清结算：去重 → 剔无效单 → 按商户聚合 → 阶梯费率 → 半数进位到分。

输入是支付网关导出的订单流水；输出是给财务的对账单。费率用**基点整数**、
舍入用**整数半数进位**——换浮点会在分位上分叉，五语就对不上了。
"""
import csv
import sys
from dataclasses import dataclass

TIERS = ((50_000, 250), (100_000, 200))  # (GMV 上限, 基点)；超出走 150


def rate_bp(gmv):
    for cap, bp in TIERS:
        if gmv < cap:
            return bp
    return 150


def fee(gmv):
    return (gmv * rate_bp(gmv) + 5_000) // 10_000


@dataclass
class Order:
    order_id: str
    merchant: str
    amount: int
    kind: str


def load(path):
    with open(path, newline="", encoding="utf-8") as handle:
        next(handle)  # 表头
        for line in csv.reader(handle):
            yield Order(line[0], line[1], int(line[2]), line[3])


def main(path):
    seen = set()
    gmv = {}
    rejects = {"dup": 0, "sign": 0, "zero": 0}
    rows = settled = 0
    for order in load(path):
        rows += 1
        if order.order_id in seen:
            rejects["dup"] += 1
            continue
        seen.add(order.order_id)
        if order.amount == 0:
            rejects["zero"] += 1
            continue
        if (order.kind == "refund") != (order.amount < 0):
            rejects["sign"] += 1
            continue
        gmv[order.merchant] = gmv.get(order.merchant, 0) + order.amount
        settled += 1

    print(f"merchants={len(gmv)} orders={rows} settled={settled} rejected={rows - settled}")
    total = total_fee = 0
    for merchant in sorted(gmv):
        gross = gmv[merchant]
        cut = fee(gross)
        total += gross
        total_fee += cut
        print(f"{merchant} gmv={gross} fee={cut} net={gross - cut}")
    print(f"total gmv={total} fee={total_fee} net={total - total_fee}")
    tail = " ".join(f"{name}={count}" for name, count in sorted(rejects.items()))
    print(f"reject {tail}")


if __name__ == "__main__":
    main(sys.argv[1])
