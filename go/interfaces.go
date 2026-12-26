package main

import (
	"fmt"
	"time"
)

// Serializable — интерфейс для типов, умеющих превращать себя в словарь.
type Serializable interface {
	Serialize() map[string]any
}

func (a Address) Serialize() map[string]any {
	return ToMap(a)
}

func (p Product) Serialize() map[string]any {
	return ToMap(p)
}

func describe(x any) string {
	switch v := x.(type) {
	case string:
		return "строка: " + v
	case int:
		return fmt.Sprintf("целое: %d", v)
	case float64:
		return fmt.Sprintf("дробное: %v", v)
	case bool:
		return fmt.Sprintf("логическое: %v", v)
	case time.Time:
		return "время: " + v.Format(time.RFC3339)
	case Address:
		return fmt.Sprintf("адрес: %s, %s, %s", v.City, v.Street, v.House)
	default:
		return fmt.Sprintf("%T: %v", x, x)
	}
}

func safeToInt(x any) (int, bool) {
	v, ok := x.(int)
	return v, ok
}

func serializeAny(x any) map[string]any {
	if s, ok := x.(Serializable); ok {
		return s.Serialize()
	}
	return nil
}