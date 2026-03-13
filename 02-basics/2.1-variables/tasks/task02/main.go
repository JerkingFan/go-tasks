// Задание 2: Статусы заказа через iota
//
// Тебе нужно:
// 1. Создать константы статусов заказа через iota (пример в README)
// 2. Написать функцию statusName(status int) string,
//    которая возвращает текстовое название статуса
//
// Ожидаемый вывод:
//   Статус 0: Новый
//   Статус 1: В работе
//   Статус 2: Выполнен
//   Статус 3: Отменён
//   Статус 99: Неизвестный статус
//
// Запусти: go run main.go

package main

import "fmt"

// TODO: объяви блок констант с iota для статусов заказа:
// StatusNew, StatusInWork, StatusDone, StatusCancelled
const (
	StatusNew = iota
	StatusInWork
	StatusDone
	StatusCancelled
)

var statusNames = map[int]string{
	StatusNew:       "Новый",
	StatusInWork:    "В работе",
	StatusDone:      "Выполнен",
	StatusCancelled: "Отменен",
}

// TODO: напиши функцию statusName, которая принимает int
// и возвращает строку с названием статуса.
// Для неизвестных значений возвращай "Неизвестный статус".

func statusName(code int) string {
	if name, ok := statusNames[code]; ok {
		return name
	}
	return "Неизвестный статус"
}

func main() {
	statuses := []int{0, 1, 2, 3, 99}
	for _, s := range statuses {
		fmt.Printf("Статус %d: %s\n", s, statusName(s))
	}
}
