# ML 甜点：纯 Python 一维最小二乘（无第三方）。
xs = [0.0, 1.0, 2.0, 3.0]
ys = [1.0, 3.0, 5.0, 7.0]
n = len(xs)
mx = sum(xs) / n
my = sum(ys) / n
var = sum((x - mx) ** 2 for x in xs) or 1.0
w = sum((x - mx) * (y - my) for x, y in zip(xs, ys)) / var
b = my - w * mx
print(f"w={w:.4f} b={b:.4f}")
