package sqlite

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
)

func (c *Client) getPrimaryKey(val reflect.Value) (string, any) {
	typ := val.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		dbTag := field.Tag.Get("db")
		if dbTag == "pk" {
			jsonTag := field.Tag.Get("json")
			if jsonTag != "" && jsonTag != "-" {
				fieldName := strings.Split(jsonTag, ",")[0]
				return fieldName, val.Field(i).Interface()
			}
		}
	}
	return "id", nil
}

func (c *Client) parseStructFields(val reflect.Value) ([]string, []string, []any) {
	typ := val.Type()
	var fields []string
	var placeholders []string
	var args []any

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		fieldVal := val.Field(i)

		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		fieldName := strings.Split(jsonTag, ",")[0]

		dbTag := field.Tag.Get("db")
		if dbTag == "pk" {
			continue
		}

		if fieldName == "created_at" || fieldName == "updated_at" {
			continue
		}

		fields = append(fields, fieldName)
		placeholders = append(placeholders, "?")
		args = append(args, fieldVal.Interface())
	}
	return fields, placeholders, args
}

func (c *Client) parseStructForUpdate(val reflect.Value) ([]string, []any) {
	typ := val.Type()
	var sets []string
	var args []any

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		fieldVal := val.Field(i)

		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		fieldName := strings.Split(jsonTag, ",")[0]

		dbTag := field.Tag.Get("db")
		if dbTag == "pk" {
			continue
		}

		if fieldName == "created_at" {
			continue
		}

		sets = append(sets, fmt.Sprintf("%s = ?", fieldName))
		args = append(args, fieldVal.Interface())
	}
	return sets, args
}

func (c *Client) parseSliceDest(dest any) (reflect.Value, reflect.Value, reflect.Type, error) {
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr || destValue.Elem().Kind() != reflect.Slice {
		return reflect.Value{}, reflect.Value{}, nil, fmt.Errorf("dest must be a pointer to a slice")
	}

	sliceValue := destValue.Elem()
	elemType := sliceValue.Type().Elem()

	return destValue, sliceValue, elemType, nil
}

func (c *Client) scanRowToStruct(row *sql.Row, dest any) error {
	val := reflect.ValueOf(dest)
	if val.Kind() != reflect.Ptr {
		return fmt.Errorf("dest must be a pointer")
	}
	val = val.Elem()

	typ := val.Type()
	var fields []any

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}
		fields = append(fields, val.Field(i).Addr().Interface())
	}

	return row.Scan(fields...)
}

func (c *Client) scanRowsToStruct(rows *sql.Rows, dest any) error {
	val := reflect.ValueOf(dest)
	if val.Kind() != reflect.Ptr {
		return fmt.Errorf("dest must be a pointer")
	}
	val = val.Elem()

	typ := val.Type()
	var fields []any

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}
		fields = append(fields, val.Field(i).Addr().Interface())
	}

	return rows.Scan(fields...)
}
