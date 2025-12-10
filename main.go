package main

import (
	"fmt"
	"log"
	"os"

	"github.com/beevik/ntp"
)

func main() {
	// Запрашиваем точное время с NTP сервера
	t, err := ntp.Time("pool.ntp.org")
	if err != nil {
		// Пишем ошибку в STDERR
		log.SetOutput(os.Stderr)
		log.Println("Ошибка получения точного времени:", err)

		// Завершаем с ненулевым кодом
		os.Exit(1)
	}

	// Вывод точного времени (STDOUT)
	fmt.Println("Точное время:", t)
}
