package main

import (
	"fmt"
	"reflect"
)

var typeRegistry = map[string]reflect.Type{}

func Register(name string, sample any) error {
	if sample == nil {
		return fmt.Errorf("Register: sample is nil")
	}
	t := reflect.TypeOf(sample)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	typeRegistry[name] = t
	return nil
}

func Create(typeName string) (any, error) {
	t, ok := typeRegistry[typeName]
	if !ok {
		return nil, fmt.Errorf("unknown type: %s", typeName)
	}
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("type %s is not a struct", typeName)
	}
	v := reflect.New(t)
	fillDemo(v.Elem())
	return v.Interface(), nil
}

func fillDemo(v reflect.Value) {
	if v.Kind() != reflect.Struct {
		return
	}
	nameField := v.FieldByName("Name")
	if nameField.IsValid() && nameField.CanSet() && nameField.Kind() == reflect.String {
		nameField.SetString("заполнено фабрикой")
	}
}

func init() {
	_ = Register("Address", Address{})
	_ = Register("Product", Product{})
	_ = Register("User", User{})
}