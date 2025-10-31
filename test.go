package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	// Аргументы запуска
	host := flag.String("host", "localhost", "Хост для подключения")
	port := flag.String("port", "80", "Порт для подключения")
	timeout := *flag.Duration("timeout", time.Second * 10, "Timeout подклюючения к адресу")
	flag.Parse()

	if *host == "" || *port == "" {
		fmt.Println("Ошибка: необходимо указать хост и порт")
		os.Exit(1)
	}

	address := *host + ":" + *port

	// Подключение
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		fmt.Printf("Ошибка подключения: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Printf("✅ Подключено к %s\n", address)
	fmt.Println("Введите команды (два Enter — для отправки блока запроса):")

	// Асинхронное чтение ответов сервера
	go func() {
		reader := bufio.NewReader(conn)
		for {
			response, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("\n⚠️  Соединение закрыто: %v\n", err)
				os.Exit(0)
			}
			fmt.Print(response)
		}
	}()

	// Сканер для пользовательского ввода
	scanner := bufio.NewScanner(os.Stdin)
	var inputBuffer string

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			// Пустая строка — отправляем накопленный блок запроса
			if inputBuffer != "" {
				// HTTP требует \r\n в конце каждого заголовка и \r\n\r\n в конце блока
				data := inputBuffer + "\r\n"
				_, err := conn.Write([]byte(data))
				if err != nil {
					fmt.Printf("Ошибка отправки: %v\n", err)
					break
				}
				inputBuffer = ""
			}
		} else {
			inputBuffer += line + "\r\n"
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Ошибка ввода: %v\n", err)
	}
}
