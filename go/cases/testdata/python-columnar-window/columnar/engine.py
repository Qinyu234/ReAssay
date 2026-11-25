from .column import Column
from .operations import TableOperations


class Table(TableOperations):
    def __init__(self, columns):
        if not isinstance(columns, dict) or not columns:
            raise ValueError("table requires named columns")
        lengths = set()
        for name, column in columns.items():
            if not isinstance(name, str) or not name:
                raise ValueError("column names must be non-empty strings")
            if not isinstance(column, Column):
                raise ValueError("table values must be Column instances")
            lengths.add(len(column))
        if len(lengths) != 1:
            raise ValueError("all columns must have equal lengths")
        self._columns = dict(columns)
        self._length = lengths.pop()

    @classmethod
    def from_columns(cls, columns):
        return cls(columns)

    def __len__(self):
        return self._length

    @property
    def names(self):
        return tuple(self._columns)

    def column(self, name):
        return self._columns[name]

    def row(self, index):
        if index < 0:
            index += self._length
        if index < 0 or index >= self._length:
            raise IndexError("row index out of range")
        return {name: column[index] for name, column in self._columns.items()}

    def iter_rows(self):
        for index in range(self._length):
            yield self.row(index)

    def iter_batches(self, batch_size):
        if not isinstance(batch_size, int) or isinstance(batch_size, bool) or batch_size < 1:
            raise ValueError("batch size must be a positive integer")
        for start in range(0, self._length, batch_size):
            stop = min(start + batch_size, self._length)
            yield {name: column.to_tuple()[start:stop] for name, column in self._columns.items()}
