package structures

import "errors"

var ErrEmpty = errors.New("структура пуста")

// IntContainer задаёт общие операции очереди и стека.
type IntContainer interface {
	Add(value int)
	Take() (int, error)
	Peek() (int, error)
	IsEmpty() bool
}

// Реализация интерфейса проверяется при компиляции.
var (
	_ IntContainer = (*Queue)(nil)
	_ IntContainer = (*Stack)(nil)
)
