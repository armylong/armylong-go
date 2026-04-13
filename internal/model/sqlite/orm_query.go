package sqlite

import (
	"fmt"
	"reflect"
	"strings"
)

func (c *Client) GetByID(tableName string, dest any, id int64) error {
	return c.FindOne(tableName, dest, "id = ?", id)
}

func (c *Client) GetByIDs(tableName string, dest any, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}

	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	where := fmt.Sprintf("id IN (%s)", strings.Join(placeholders, ", "))
	return c.Find(tableName, dest, where, args...)
}

func (c *Client) FindOne(tableName string, dest any, where string, args ...any) error {
	sql := fmt.Sprintf("SELECT * FROM %s WHERE %s LIMIT 1", tableName, where)
	row := c.db.QueryRow(sql, args...)
	return c.scanRowToStruct(row, dest)
}

func (c *Client) Find(tableName string, dest any, where string, args ...any) error {
	sql := fmt.Sprintf("SELECT * FROM %s WHERE %s", tableName, where)
	rows, err := c.db.Query(sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	destValue, sliceValue, elemType, err := c.parseSliceDest(dest)
	if err != nil {
		return err
	}
	_ = destValue

	for rows.Next() {
		var elem reflect.Value
		if elemType.Kind() == reflect.Ptr {
			elem = reflect.New(elemType.Elem())
			if err := c.scanRowsToStruct(rows, elem.Interface()); err != nil {
				return err
			}
			sliceValue.Set(reflect.Append(sliceValue, elem))
		} else {
			elem = reflect.New(elemType).Elem()
			if err := c.scanRowsToStruct(rows, elem.Addr().Interface()); err != nil {
				return err
			}
			sliceValue.Set(reflect.Append(sliceValue, elem))
		}
	}
	return rows.Err()
}

func (c *Client) FindAll(tableName string, dest any) error {
	sql := fmt.Sprintf("SELECT * FROM %s", tableName)
	rows, err := c.db.Query(sql)
	if err != nil {
		return err
	}
	defer rows.Close()

	_, sliceValue, elemType, err := c.parseSliceDest(dest)
	if err != nil {
		return err
	}

	for rows.Next() {
		var elem reflect.Value
		if elemType.Kind() == reflect.Ptr {
			elem = reflect.New(elemType.Elem())
			if err := c.scanRowsToStruct(rows, elem.Interface()); err != nil {
				return err
			}
			sliceValue.Set(reflect.Append(sliceValue, elem))
		} else {
			elem = reflect.New(elemType).Elem()
			if err := c.scanRowsToStruct(rows, elem.Addr().Interface()); err != nil {
				return err
			}
			sliceValue.Set(reflect.Append(sliceValue, elem))
		}
	}
	return rows.Err()
}

func (c *Client) Count(tableName string, where string, args ...any) (int64, error) {
	sql := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s", tableName, where)
	var count int64
	err := c.db.QueryRow(sql, args...).Scan(&count)
	return count, err
}

func (c *Client) CountAll(tableName string) (int64, error) {
	sql := fmt.Sprintf("SELECT COUNT(*) FROM %s", tableName)
	var count int64
	err := c.db.QueryRow(sql).Scan(&count)
	return count, err
}
