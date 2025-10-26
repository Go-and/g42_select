package main

import (
    "fmt"
    "time"
)

func main() {
    // Создаем два канала для примера
    ch1 := make(chan string)
    ch2 := make(chan string)

    // Горутина для отправки сообщения в ch1 через 2 секунды
    go func() {
        time.Sleep(2 * time.Second)
        ch1 <- "сообщение из первого канала"
    }()

    // Горутина для отправки сообщения в ch2 через 1 секунду
    go func() {
        time.Sleep(1 * time.Second)
        ch2 <- "сообщение из второго канала"
    }()

    // Используем select для ожидания общения каналов
    for i := 0; i < 2; i++ {
        select {
        case msg1 := <-ch1:
            fmt.Println("Получено:", msg1)
        case msg2 := <-ch2:
            fmt.Println("Получено:", msg2)
        case <-time.After(3 * time.Second): // Таймаут через 3 секунды
            fmt.Println("Время вышло!")
            return
        }
    }
}


//пример с default:
//select {
//case msg := <-ch:
//    fmt.Println(msg)
//default:
//    fmt.Println("Сообщений нет") // Выполнится немедленно если ch пуст
//}