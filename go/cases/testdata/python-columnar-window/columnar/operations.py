from .column import Column


class TableOperations:
    def select(self, names):
        selected = tuple(names)
        if not selected:
            raise ValueError("projection requires at least one column")
        return self._from_mapping({name: self._columns[name] for name in selected})

    def where(self, predicate):
        indices = [index for index, row in enumerate(self.iter_rows()) if predicate(row)]
        return self.take(indices)

    def take(self, indices):
        selected = list(indices)
        columns = {}
        for name, column in self._columns.items():
            values = [column[index] for index in selected]
            columns[name] = Column(column.kind, values)
        return self._from_mapping(columns)

    def _from_mapping(self, columns):
        return type(self).from_columns(columns)
