package main

import (
	"fmt"
)

type INFamily interface {
	GetParent() string
	GetChildren() []string
}

type IEFamily interface {
	GetParent() string
	GetChildren() []string
}

type NFamily struct {
	Parent string
}

func (h *NFamily) GetParent() string {
	return h.Parent
}

func (h *NFamily) GetChildren() []string {
	return []string{"Jack", "Jill", "Joan"}
}

type EFamily struct {
	NFamily
}

func (e *EFamily) EGetParent() string {
	return e.Parent
}

func (e *EFamily) GrandChildren() []string {
	return e.GetChildren()
}

type Family struct {
	INFamily
	IEFamily
}

func NewFamily(n INFamily, e IEFamily) *Family {
	return &Family{INFamily: n, IEFamily: e}
}

func main() {
	n := &NFamily{Parent: "Mary"}
	e := &EFamily{NFamily: *n}
	fmt.Println(n.GetParent())
	fmt.Println(e.EGetParent())
	fmt.Println(e.GetChildren())

}
