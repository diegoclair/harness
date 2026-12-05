package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func printRows[T any](inv *invocation, rows []T, header []string, cells func(T) []string) error {
	if inv.json {
		if rows == nil {
			rows = []T{}
		}
		enc := json.NewEncoder(inv.out)
		enc.SetIndent("", "  ")
		return enc.Encode(rows)
	}
	if _, err := fmt.Fprintln(inv.out, strings.Join(header, "\t")); err != nil {
		return err
	}
	for _, row := range rows {
		values := cells(row)
		for i, v := range values {
			values[i] = strings.NewReplacer("\t", " ", "\n", " ", "\r", " ").Replace(v)
		}
		if _, err := fmt.Fprintln(inv.out, strings.Join(values, "\t")); err != nil {
			return err
		}
	}
	return nil
}
