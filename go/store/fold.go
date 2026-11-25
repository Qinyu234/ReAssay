package store

import (
	"database/sql/driver"
	"errors"

	"golang.org/x/text/cases"
	"modernc.org/sqlite"
)

func registerFold() error {
	return sqlite.RegisterDeterministicScalarFunction("reassay_fold", 1,
		func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			if len(args) != 1 {
				return nil, errors.New("reassay_fold expects one argument")
			}
			text, ok := args[0].(string)
			if !ok {
				return args[0], nil
			}
			return cases.Fold().String(text), nil
		})
}
