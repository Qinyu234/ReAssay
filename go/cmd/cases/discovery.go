package main

import (
	"fmt"
	"strings"

	"reassay/cases"
)

func loadAndValidate(root, only string) ([]cases.Plan, error) {
	if err := validate(root); err != nil {
		return nil, err
	}
	dirs, err := cases.Discover(root)
	if err != nil {
		return nil, err
	}
	plans := make([]cases.Plan, 0, len(dirs))
	for _, dir := range dirs {
		plan, err := cases.Load(dir)
		if err != nil {
			return nil, err
		}
		if only == "" || strings.HasPrefix(plan.ID, only) {
			plans = append(plans, plan)
		}
	}
	if len(plans) == 0 {
		return nil, fmt.Errorf("no fixture matches -only %q", only)
	}
	return plans, nil
}

func validate(root string) error {
	dirs, err := cases.Discover(root)
	if err != nil {
		return err
	}
	if err := cases.CheckSources(root); err != nil {
		return err
	}
	for _, dir := range dirs {
		plan, err := cases.Load(dir)
		if err != nil {
			return err
		}
		if err := cases.CheckFixtureFiles(dir, plan); err != nil {
			return err
		}
	}
	return nil
}
