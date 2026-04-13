package sqlite

import (
	"database/sql"
	"fmt"
	"reflect"
)

func (c *Client) ScanRows(rows *sql.Rows, dest any) error {
	defer rows.Close()

	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr || destValue.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("dest must be a pointer to a slice")
	}

	sliceValue := destValue.Elem()
	elemType := sliceValue.Type().Elem()

	var results []reflect.Value

	for rows.Next() {
		elem := reflect.New(elemType).Elem()

		if elem.Kind() == reflect.Ptr {
			elem.Set(reflect.New(elemType.Elem()))
			if err := scanRow(rows, elem.Interface()); err != nil {
				return err
			}
		} else {
			if err := scanRow(rows, elem.Addr().Interface()); err != nil {
				return err
			}
		}

		results = append(results, elem)
	}

	if err := rows.Err(); err != nil {
		return err
	}

	sliceValue.Set(reflect.Append(sliceValue, results...))
	return nil
}

func scanRow(rows *sql.Rows, dest any) error {
	return rows.Scan(dest)
}

func (c *Client) ScanRow(row *sql.Row, dest ...any) error {
	return row.Scan(dest...)
}

func (c *Client) QueryAndScan(query string, dest any, args ...any) error {
	rows, err := c.Query(query, args...)
	if err != nil {
		return err
	}
	return c.ScanRows(rows, dest)
}
