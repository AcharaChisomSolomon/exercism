package sqlbuilder

import (
	"fmt"
	"strings"
)

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	s := ""
	if columns == nil || len(columns) == 0 {
		s = "*"
	} else {
		s = strings.Join(columns, ", ")
	}
	
	return fmt.Sprintf("SELECT %s FROM %s;", s, table)
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) []string {
	inserts := []string{}
	
	columns := ""
	values  := ""
	for _, column := range rows {
		for _, col := range column {
			columns += col.Column + ", "
			values  += "'" + col.Value + "'" + ", "
		}
		inserts = append(
			inserts, 
			fmt.Sprintf(
				"INSERT INTO %s (%s) VALUES (%s);",
				table,
				columns[:len(columns) - 2], 
				values[:len(values) - 2],
			),
		)
		columns = ""
		values  = ""
	}

	return inserts
}
