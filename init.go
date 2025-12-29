package main

import (
	"log"
)

func main() {
	// Dependency injection
	title := Title("fx")
	publisher := &Publisher{title: &title}
	car := &Car{}

	// Service
	service := NewMainService(publisher, car)
	service.Run()
	service.publisher.Publish2()
	service.car.Start()
	service.car.Stop()

}

// Main service (class like)
type MainService struct {
	publisher IPublisher
	car       ICar
}

// contructor(init) --> Interface don't need a pointer
func NewMainService(publisher IPublisher, car ICar) *MainService {
	return &MainService{
		publisher: publisher,
		car:       car,
	}
}

// Method
func (s *MainService) Run() {
	s.publisher.Publish()
	log.Println("MainService.Run()")
}

type Title string

// Dependency
type Publisher struct {
	title *Title
}

// constructor(init)
func NewPublisher(title *Title) *Publisher {
	return &Publisher{title: title}
}

// Method
func (p *Publisher) Publish() {
	log.Println("Publisher.Publish(): ", *p.title)
}

func (p *Publisher) Publish2() {
	log.Println("Publisher.Publish2(): ", *p.title)
}

// Also depend on abstraction instead of concrete type
type IPublisher interface {
	Publish()
	Publish2()
}

type Car struct {
	Name  string
	Color string
	Year  int
}

func (c *Car) Start() {
	log.Println("Car.Start()")
	c.Color = "red"
	c.Year = 2022
	c.Name = "Honda"
	log.Println(c)
}

func (c *Car) Stop() {
	log.Println("Car.Stop()")
	c.Color = "blue"
	c.Year = 2023
	c.Name = "Toyota"
	log.Println(c)
}

type ICar interface {
	Start()
	Stop()
}
