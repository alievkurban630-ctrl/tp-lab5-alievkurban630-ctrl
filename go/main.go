package main

import (
	"fmt"
	"time"
)

func main() {
	u := User{
		Name:    "Анна",
		Email:   "anna@mail.ru",
		Address: Address{"Ставрополь", "Ленина", "1"},
		Registered: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
		Products: []Product{{Name: "Кофе", Price: 350.0,
			Warehouse: Address{"Москва", "Тверская", "7"}}},
	}
	m := ToMap(u)
	fmt.Printf("ToMap: %v\n", m)

	var u2 User
	if err := FromMap(m, &u2); err != nil {
		fmt.Println("FromMap error:", err)
	}
	fmt.Printf("FromMap: %+v\n", u2)

	fmt.Println(describe("Анна"))
	fmt.Println(describe(Address{"Ставрополь", "Ленина", "1"}))
	fmt.Println(safeToInt("не число"))

	var s any = Address{"Ставрополь", "Ленина", "1"}
	fmt.Println(serializeAny(s))

	obj, err := Create("Address")
	fmt.Println(obj, err)
	_, err = Create("NoSuchType")
	fmt.Println(err)
}