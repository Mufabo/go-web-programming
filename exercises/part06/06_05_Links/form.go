package main

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
)

// bindForm copies the values of a submitted form into the struct that dst
// points to. A field is filled if it has a tag naming its form field, such
// as `form:"title"`. String fields get the value with surrounding spaces
// removed; int fields get the value converted to a number. An empty value
// leaves the field as it is. Only the body of the request is read, not the
// parameters in its address.
//
// This is a small version of what Spring's @ModelAttribute does, and of
// what libraries such as github.com/go-playground/form do.
func bindForm(r *http.Request, dst any) error {
	if err := r.ParseForm(); err != nil {
		return err
	}
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return errors.New("bindForm: dst must be a pointer to a struct")
	}
	v = v.Elem()
	for i := range v.NumField() {
		name := v.Type().Field(i).Tag.Get("form")
		value := strings.TrimSpace(r.PostForm.Get(name))
		if name == "" || value == "" {
			continue
		}
		field := v.Field(i)
		if !field.CanSet() {
			return fmt.Errorf("bindForm: the field %s is not exported", v.Type().Field(i).Name)
		}
		switch field.Kind() {
		case reflect.String:
			field.SetString(value)
		case reflect.Int, reflect.Int64:
			n, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return fmt.Errorf("the field %s must be a whole number", name)
			}
			field.SetInt(n)
		default:
			return fmt.Errorf("bindForm: fields of type %s are not supported", field.Type())
		}
	}
	return nil
}
