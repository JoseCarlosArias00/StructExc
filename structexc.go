package main

import (
	"fmt"
)

type contactInfo struct {
	Email   string
	ZipCode int
}

type Person struct {
	FirstName string
	LastName  string
	Age       int
	contactInfo
}

func main() {
	alex := Person{
		FirstName: "Alex",
		LastName:  "Johnson",
		Age:       30,
		contactInfo: contactInfo{
			Email:   "alex.johnson@example.com",
			ZipCode: 12345,
		},
	}
	alexPointer := &alex
	alexPointer.updateName("Smith")
	alex.print()
}
func (pointerToPerson *Person) updateName(newFirstName string) {
	(*pointerToPerson).FirstName = newFirstName
}

func (p Person) print() {
	fmt.Printf("%+v", p)

}
