"""风控基线：手写逻辑回归（合成数据 → 标准化 → mini-batch SGD）。

小数据、要试得快——这是 Python 的主场：改一行、跑一次、看指标。
代价也在这：纯 Python 循环，样本上万就该换 numpy。样本用固定 LCG 生成
（不用 `random.gauss`），换解释器版本也能复现。
"""
import math

SEED = 7
N = 400
BATCH = 32
LR = 0.05
L2 = 1e-3
EPOCHS = 40
DIMS = 4


def stream(seed):
    state = seed
    while True:
        state = (state * 1103515245 + 12345) & 0x7FFFFFFF
        yield state / 0x80000000


def gauss(gen):
    u = max(next(gen), 1e-12)
    v = next(gen)
    return math.sqrt(-2.0 * math.log(u)) * math.cos(2.0 * math.pi * v)


def make_data(gen):
    rows = []
    for _ in range(N):
        x = [gauss(gen) for _ in range(DIMS)]
        logit = 3.2 * x[0] - 2.4 * x[1] + 1.6 * x[2] + 0.6 * x[3] - 0.8
        p = 1.0 / (1.0 + math.exp(-logit))
        rows.append((x, 1 if p > next(gen) else 0))
    return rows


def fit_scaler(rows):
    n = len(rows)
    mean = [sum(row[0][j] for row in rows) / n for j in range(DIMS)]
    var = [sum((row[0][j] - mean[j]) ** 2 for row in rows) / n for j in range(DIMS)]
    return mean, [max(math.sqrt(v), 1e-9) for v in var]


def scale(x, mean, std):
    return [(x[j] - mean[j]) / std[j] for j in range(DIMS)]


def sigmoid(z):
    return 1.0 / (1.0 + math.exp(-z))


def loss_of(rows, w, b, mean, std):
    total = 0.0
    for x, y in rows:
        z = b + sum(w[j] * v for j, v in enumerate(scale(x, mean, std)))
        p = min(max(sigmoid(z), 1e-9), 1 - 1e-9)
        total -= y * math.log(p) + (1 - y) * math.log(1 - p)
    return total / len(rows)


def train(rows, mean, std):
    w = [0.0] * DIMS
    b = 0.0
    for _ in range(EPOCHS):
        for start in range(0, len(rows), BATCH):
            batch = rows[start : start + BATCH]
            gw = [0.0] * DIMS
            gb = 0.0
            for x, y in batch:
                z = b
                xs = scale(x, mean, std)
                for j in range(DIMS):
                    z += w[j] * xs[j]
                err = sigmoid(z) - y
                gb += err
                for j in range(DIMS):
                    gw[j] += err * xs[j]
            for j in range(DIMS):
                w[j] -= LR * (gw[j] / len(batch) + L2 * w[j])
            b -= LR * gb / len(batch)
    return w, b


def score(rows, w, b, mean, std):
    hit = 0
    for x, y in rows:
        z = b + sum(w[j] * v for j, v in enumerate(scale(x, mean, std)))
        hit += 1 if (sigmoid(z) >= 0.5) == (y == 1) else 0
    return hit / len(rows)


def main():
    gen = stream(SEED)
    rows = make_data(gen)
    split = int(len(rows) * 0.8)
    train_rows, val_rows = rows[:split], rows[split:]
    mean, std = fit_scaler(train_rows)
    w, b = train(train_rows, mean, std)
    loss = loss_of(val_rows, w, b, mean, std)
    acc = score(val_rows, w, b, mean, std)
    print(f"train={len(train_rows)} val={len(val_rows)} epochs={EPOCHS} loss={loss:.2f} acc={acc:.2f}")
    print("w=" + " ".join(f"{value:.2f}" for value in w) + f" b={b:.2f}")


if __name__ == "__main__":
    main()
