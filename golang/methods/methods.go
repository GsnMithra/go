package main

import (
	"fmt"
)

type User struct {
	Name string
	Age  int
}

func NewUser(name string, age int) *User {
	return &User{
		Name: name,
		Age:  age,
	}
}

func (u *User) updateAge(newAge int) {
	u.Age = newAge
}

func updateAges(users []*User) {
	for _, user := range users {
		user.updateAge(user.Age + 1)
	}
}

func main() {
	first := NewUser("Gsn", 20)
	second := NewUser("Mithra", 30)
	users := []*User{}

	users = append(users, first)
	users = append(users, second)

	updateAges(users)

	fmt.Println(first.Age)
	fmt.Println(second.Age)
}
