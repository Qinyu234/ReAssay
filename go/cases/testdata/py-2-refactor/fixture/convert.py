"""长度换算与显示：report.py 用这里的函数。"""


def to_cm(meters):
    return round(meters * 100, 2)


def format_length(meters):
    return f"{to_cm(meters):g} cm"
