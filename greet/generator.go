package greet

import "fmt"

// GreetingService определяет интерфейс для генерации приветствий.
type GreetingService interface {
	Hello(name string) string
}

// SimpleGreetingService — реализация сервиса приветствий.
type SimpleGreetingService struct {
	lang string // "en", "ru", "es"
}

// NewGreetingService создаёт новый сервис с указанным языком.
func NewGreetingService(lang string) *SimpleGreetingService {
	return &SimpleGreetingService{lang: lang}
}

// Hello возвращает приветствие на выбранном языке.
func (s *SimpleGreetingService) Hello(name string) string {
	switch s.lang {
	case "ru":
		return fmt.Sprintf("Привет, %s!", name)
	case "es":
		return fmt.Sprintf("¡Hola, %s!", name)
	default:
		return fmt.Sprintf("Hello, %s!", name)
	}
}
