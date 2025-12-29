package main

import "fmt"

type Notifier interface {
	Notify(message string)
}

// Struct with optional delegate
type Service struct {
	notifier Notifier // Optional
}

// Method with optional delegate
func (s *Service) Notify(message string) {
	if s.notifier != nil {
		s.notifier.Notify(message)
	}
}

// EmailNotifier implements Notifier interface
type EmailNotifier struct {
	email string
}

func (e *EmailNotifier) Notify(message string) {
	// Send email notification
	fmt.Println("Sending email notification to", e.email)
}

// SMSNotifier implements Notifier interface
type SMSNotifier struct {
	phone string
}

func (s *SMSNotifier) Notify(message string) {
	// Send SMS notification
	fmt.Println("Sending SMS notification to", s.phone)
}

func main() {
	service := &Service{} // no notifier no problem
	service.Notify("Hello, world!")

	service.notifier = &EmailNotifier{email: "user@example.com"}
	service.Notify("Hello, world!")

	service.notifier = &SMSNotifier{phone: "123456789"}
	service.Notify("Hello, world!")

}
