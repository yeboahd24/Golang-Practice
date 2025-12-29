
// package main
//
// import (
// 	"go.uber.org/fx"
// 	"log"
// )
//
// func main() {
// 	// Dependency injection
// 	// title := Title("fx")
// 	// publisher := &Publisher{title: &title}
//
// 	// Service
// 	// service := NewMainService(publisher)
// 	// service.Run()
//
// 	// using fx
// 	fx.New(
// 		fx.Provide(
// 			NewMainService,
// 			fx.Annotate(
// 				NewPublisher,
// 				fx.As(new(IPublisher)),
// 			),
// 			func() *Title {
// 				t := Title("fx")
// 				return &t
// 			},
// 		),
// 		fx.Invoke(func(s *MainService) {
// 			s.Run()
// 		}),
// 	).Run()
// }
//
// // Main service (class like)
// type MainService struct {
// 	publisher IPublisher
// }
//
// // contructor(init) --> Interface don't need a pointer
// func NewMainService(publisher IPublisher) *MainService {
// 	return &MainService{
// 		publisher: publisher,
// 	}
// }
//
// // Method
// func (s *MainService) Run() {
// 	s.publisher.Publish()
// 	log.Println("MainService.Run()")
// }
//
// type Title string
//
// // Dependency
// type Publisher struct {
// 	title *Title
// }
//
// // constructor(init)
// func NewPublisher(title *Title) *Publisher {
// 	return &Publisher{title: title}
// }
//
// // Method
// func (p *Publisher) Publish() {
// 	log.Println("Publisher.Publish(): ", *p.title)
// }
//
// // Also depend on abstraction instead of concrete type
// type IPublisher interface {
// 	Publish()
// }
