package main

import "fmt"

type Person struct {
	name    string
	age     int
	hobbies []string
	address Address
}

type Address struct {
	city   string
	street string
}

func (p Person) GrowOlder() {
	p.age += 1
}

func (p *Person) GrowOlderPointer() {
	p.age += 1
}

func (p Person) AddHobby(hobby string) {
	p.hobbies = append(p.hobbies, hobby)
}

func (p *Person) AddHobbyPointer(hobby string) {
	p.hobbies = append(p.hobbies, hobby)
}

func (p Person) UpdateAddress(addr Address) {
	p.address = addr
}

func (p *Person) UpdateAddressPointer(addr Address) {
	p.address = addr
}

func (p Person) PrintInfo() {
	fmt.Printf("Name = %v, Age = %d, ", p.name, p.age)
	fmt.Printf("Hobbies include %v, ", p.hobbies)
	fmt.Printf("Address = %v\n", p.address)
}

func main() {
	p1 := Person{
		name:    "John",
		age:     50,
		hobbies: make([]string, 0),
	}
	p1.PrintInfo()

	newAddr := Address{city: "New York", street: "Baker Street"}
	p1.GrowOlder()
	p1.AddHobby("Drawing")
	p1.UpdateAddress(newAddr)
	p1.PrintInfo()

	p1.GrowOlderPointer()
	p1.AddHobbyPointer("Drawing")
	p1.UpdateAddressPointer(newAddr)
	p1.PrintInfo()
}
