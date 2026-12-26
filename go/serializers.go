package main

import (
	"fmt"
	"reflect"
	"time"
)

var timeType = reflect.TypeOf(time.Time{})

// ToMap рекурсивно преобразует объект произвольного типа в map[string]any.
func ToMap(obj any) map[string]any {
	if obj == nil {
		return nil
	}
	v := reflect.ValueOf(obj)
	res := toMapValue(v)
	if m, ok := res.(map[string]any); ok {
		return m
	}
	return map[string]any{"value": res}
}

func toMapValue(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}

	if v.Type() == timeType {
		t := v.Interface().(time.Time)
		return t.Format(time.RFC3339)
	}

	switch v.Kind() {
	case reflect.Ptr:
		if v.IsNil() {
			return nil
		}
		return toMapValue(v.Elem())

	case reflect.Struct:
		t := v.Type()
		res := map[string]any{"__class__": t.Name()}
		for i := 0; i < v.NumField(); i++ {
			fieldType := t.Field(i)
			if !fieldType.IsExported() {
				continue
			}
			res[fieldType.Name] = toMapValue(v.Field(i))
		}
		return res

	case reflect.Slice, reflect.Array:
		res := make([]any, v.Len())
		for i := 0; i < v.Len(); i++ {
			res[i] = toMapValue(v.Index(i))
		}
		return res

	case reflect.Map:
		res := map[string]any{}
		for _, k := range v.MapKeys() {
			res[fmt.Sprint(k.Interface())] = toMapValue(v.MapIndex(k))
		}
		return res

	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	case reflect.Bool:
		return v.Bool()
	case reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return toMapValue(v.Elem())
	default:
		return v.Interface()
	}
}

// FromMap восстанавливает объект obj из словаря, полученного из ToMap.
func FromMap(m map[string]any, obj any) error {
	if obj == nil {
		return fmt.Errorf("FromMap: obj is nil")
	}
	v := reflect.ValueOf(obj)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return fmt.Errorf("FromMap: obj must be a non-nil pointer")
	}
	return fromMapStruct(m, v.Elem())
}

func fromMapStruct(m map[string]any, v reflect.Value) error {
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("FromMap: expected struct, got %s", v.Kind())
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		fieldType := t.Field(i)
		if !fieldType.IsExported() {
			continue
		}
		field := v.Field(i)
		if !field.CanSet() {
			continue
		}

		raw, ok := m[fieldType.Name]
		if !ok || raw == nil {
			continue
		}

		if err := setField(field, raw); err != nil {
			return fmt.Errorf("field %s: %w", fieldType.Name, err)
		}
	}
	return nil
}

func setField(field reflect.Value, raw any) error {
	if field.Type() == timeType {
		s, ok := raw.(string)
		if !ok {
			return fmt.Errorf("expected string for time.Time, got %T", raw)
		}
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return err
		}
		field.Set(reflect.ValueOf(t))
		return nil
	}

	switch field.Kind() {
	case reflect.Struct:
		sub, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("expected map for struct, got %T", raw)
		}
		return fromMapStruct(sub, field)

	case reflect.Slice:
		items, ok := raw.([]any)
		if !ok {
			return fmt.Errorf("expected []any for slice, got %T", raw)
		}
		slice := reflect.MakeSlice(field.Type(), len(items), len(items))
		for i, item := range items {
			elem := slice.Index(i)
			if err := setField(elem, item); err != nil {
				return fmt.Errorf("index %d: %w", i, err)
			}
		}
		field.Set(slice)
		return nil

	case reflect.String:
		s, ok := raw.(string)
		if !ok {
			return fmt.Errorf("expected string, got %T", raw)
		}
		field.SetString(s)
		return nil

	case reflect.Float32, reflect.Float64:
		switch n := raw.(type) {
		case float64:
			field.SetFloat(n)
		case int:
			field.SetFloat(float64(n))
		default:
			return fmt.Errorf("expected number, got %T", raw)
		}
		return nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		switch n := raw.(type) {
		case int:
			field.SetInt(int64(n))
		case int64:
			field.SetInt(n)
		case float64:
			field.SetInt(int64(n))
		default:
			return fmt.Errorf("expected int, got %T", raw)
		}
		return nil

	case reflect.Bool:
		b, ok := raw.(bool)
		if !ok {
			return fmt.Errorf("expected bool, got %T", raw)
		}
		field.SetBool(b)
		return nil
	}

	return fmt.Errorf("unsupported kind %s", field.Kind())
}