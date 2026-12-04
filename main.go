package main

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

func handleConnection(connection net.Conn) {
	defer connection.Close()
	fmt.Println(connection.RemoteAddr())
	fmt.Println("You are listening.")
	connection.SetDeadline(time.Now().Add(5 * time.Second))

	reader := bufio.NewReader(connection)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		fmt.Println(line)
	}

}

func main() {

	//host := "127.0.0.1"

	listening, err := net.Listen("tcp", ":2121")

	if err != nil {
		fmt.Println("There was an error while listening")
	} else {
		// Main loop
		for {

			connection, err := listening.Accept()

			if err != nil {
				fmt.Println("There was an error in connection")
			} else {
				go handleConnection(connection)
			}
		}
	}
}
