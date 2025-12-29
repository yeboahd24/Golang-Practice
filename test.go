package main

import (
	"fmt"
)

type User struct {
	ID   int
	Name string
}

// coupled
func recordLogin(user *User) {
	fmt.Println("recordLogin", user.ID)
}

// decoupled
type IDInterface interface {
	GetID() int
}

func (u *User) GetID() int {
	return u.ID
}

func recordLogin2(user IDInterface) {
	fmt.Println("recordLogin2", user.GetID())
}

func main() {
	user := &User{ID: 1, Name: "fx"}
	recordLogin(user)
	recordLogin2(user)
}
