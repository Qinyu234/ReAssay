class Column:
    def __init__(self, kind, values):
        if kind not in {"int", "float", "str", "bool"}:
            raise ValueError("unsupported column kind")
        items = tuple(values)
        validator = {
            "int": lambda value: isinstance(value, int) and not isinstance(value, bool),
            "float": lambda value: isinstance(value, (int, float)) and not isinstance(value, bool),
            "str": lambda value: isinstance(value, str),
            "bool": lambda value: isinstance(value, bool),
        }[kind]
        for index, value in enumerate(items):
            if value is not None and not validator(value):
                raise ValueError(f"column {kind} has an invalid value at row {index}")
        if kind == "float":
            items = tuple(None if value is None else float(value) for value in items)
        self.kind = kind
        self._values = items

    def __len__(self):
        return len(self._values)

    def __getitem__(self, index):
        return self._values[index]

    def __iter__(self):
        return iter(self._values)

    def to_tuple(self):
        return self._values
