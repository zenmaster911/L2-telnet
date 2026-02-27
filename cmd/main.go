package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/zenmaster911/L2-telnet/client"
)

func main() {
	tmt := flag.Int("timeout", 10, "dial tiemout")
	var host string
	var port int
	fmt.Println("введите host и port через пробел")
	if _, err := fmt.Scan(&host, &port); err != nil {
		log.Fatal("failed to receive host and port data")
	}

	dialler := client.NewTelnetDialer(*tmt)
	p := strconv.Itoa(port)
	conn, err := dialler.Dialer.Dial("tcp", host+":"+p)
	fmt.Println("connection success")
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return
	}
	defer conn.Close()

	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			fmt.Println("Сервер:", scanner.Text())
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		fmt.Fprintf(conn, "%s\n", scanner.Text())
	}

	fmt.Println("connection closed wit ctrl + D command")
}
