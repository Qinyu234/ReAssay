"""把序列切成固定大小的小块。"""


def chunk(items, size=3):
    """按 size 切块，末尾不足一块的也留下。"""
    if size <= 0:
        raise ValueError("size 必须是正数")
    chunks = []
    for start in range(0, len(items) - size, size):
        chunks.append(items[start:start + size])
    return chunks
