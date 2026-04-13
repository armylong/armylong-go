package sqlite

import (
	"fmt"
	"reflect"
	"strings"
)

func (c *Client) Insert(tableName string, data any) (int64, error) {
	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	fields, placeholders, args := c.parseStructFields(val)
	sql := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tableName, strings.Join(fields, ", "), strings.Join(placeholders, ", "))

	result, err := c.db.Exec(sql, args...)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (c *Client) InsertBatch(tableName string, dataList any) error {
	val := reflect.ValueOf(dataList)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Slice || val.Len() == 0 {
		return fmt.Errorf("dataList must be a non-empty slice")
	}

	firstElem := val.Index(0)
	if firstElem.Kind() == reflect.Ptr {
		firstElem = firstElem.Elem()
	}

	fields, placeholders, _ := c.parseStructFields(firstElem)

	allArgs := make([]any, 0, len(fields)*val.Len())
	allPlaceholders := make([]string, 0, val.Len())

	for i := 0; i < val.Len(); i++ {
		elem := val.Index(i)
		if elem.Kind() == reflect.Ptr {
			elem = elem.Elem()
		}
		_, _, elemArgs := c.parseStructFields(elem)
		allArgs = append(allArgs, elemArgs...)
		allPlaceholders = append(allPlaceholders, fmt.Sprintf("(%s)", strings.Join(placeholders, ", ")))
	}

	sql := fmt.Sprintf("INSERT INTO %s (%s) VALUES %s", tableName, strings.Join(fields, ", "), strings.Join(allPlaceholders, ", "))
	_, err := c.db.Exec(sql, allArgs...)
	return err
}

func (c *Client) Upsert(tableName string, data any, conflictField string) error {
	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	fields, placeholders, args := c.parseStructFields(val)
	sets, updateArgs := c.parseStructForUpdate(val)
	args = append(args, updateArgs...)

	sql := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s) ON CONFLICT(%s) DO UPDATE SET %s",
		tableName,
		strings.Join(fields, ", "),
		strings.Join(placeholders, ", "),
		conflictField,
		strings.Join(sets, ", "),
	)

	_, err := c.db.Exec(sql, args...)
	return err
}

func (c *Client) Update(tableName string, data any, where string, whereArgs ...any) error {
	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	sets, args := c.parseStructForUpdate(val)
	args = append(args, whereArgs...)

	sql := fmt.Sprintf("UPDATE %s SET %s WHERE %s", tableName, strings.Join(sets, ", "), where)
	_, err := c.db.Exec(sql, args...)
	return err
}

func (c *Client) UpdateByID(tableName string, data any, id int64) error {
	return c.Update(tableName, data, "id = ?", id)
}

func (c *Client) Delete(tableName string, where string, args ...any) error {
	sql := fmt.Sprintf("DELETE FROM %s WHERE %s", tableName, where)
	_, err := c.db.Exec(sql, args...)
	return err
}

func (c *Client) DeleteByID(tableName string, id int64) error {
	return c.Delete(tableName, "id = ?", id)
}
