package todo

import "github.com/kadirdeniz/golang-base-project/internal/core/ports"

type Service struct {
	todos ports.TodoRepository
}

func NewService(todos ports.TodoRepository) *Service {
	return &Service{todos: todos}
}
