package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

type connectionData struct {
	User           string
	Password       string
	Addr           string
	ConnectionTime time.Time
}

func handleReading(connection net.Conn, deadLine time.Time, reader bufio.Reader) (string, error) {
	// Maximum time it waits for the response
	connection.SetDeadline(deadLine)
	line, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("There was an error while getting back the message or user disconnected\r\n")
		return "", errors.New("Error in the message")
	}

	return line, nil
}

func handleUsername(connection net.Conn, username string, userData *connectionData) {
	if len(username) <= 0 {
		fmt.Fprintf(connection, "Invalid username\r\n")
	} else {
		userData.User = username
		fmt.Fprintf(connection, "331 User name okay, need password.\r\n")
	}
}

func handlePassword(connection net.Conn, password string, userData *connectionData) {
	if userData.User == "" {
		fmt.Fprintf(connection, "503 Bad sequence of commands.\r\n")
	} else if len(password) <= 0 {
		fmt.Fprintf(connection, "Invalid password\r\n")
	} else {
		userData.Password = password
		saveLog(*userData)
		userData.User = ""
		userData.Password = ""
		fmt.Fprintf(connection, "530 Not logged in.\r\n")
	}
}

func saveLog(userData connectionData) {
	// Hacer cosas
}

func handleConnection(connection net.Conn) {
	// When the func stops it close the connection
	defer connection.Close()
	fmt.Println(connection.RemoteAddr())
	newData := connectionData{"", "", connection.RemoteAddr().String(), time.Now()}
	fmt.Println("New connection from " + newData.Addr)

	reader := bufio.NewReader(connection)

	// Ask for a user
	fmt.Fprintf(connection, "220 Service ready for new user.\r\n")

	quit := false

	for !quit {
		line, err := handleReading(connection, time.Now().Add(time.Minute), *reader)
		if err != nil {
			break
		}

		lineSplit := strings.Fields(line)

		if len(lineSplit) == 0 {
			continue
		}

		switch strings.ToUpper(lineSplit[0]) {
		case "USER":
			if len(lineSplit) <= 1 || len(lineSplit) > 2 {
				fmt.Fprintf(connection, "501 Syntax error in parameters or arguments.\r\n")
			} else {
				handleUsername(connection, lineSplit[1], &newData)
			}
		case "PASS":
			if len(lineSplit) <= 1 || len(lineSplit) > 2 {
				fmt.Fprintf(connection, "501 Syntax error in parameters or arguments.\r\n")
			} else {
				handlePassword(connection, lineSplit[1], &newData)
			}
		case "QUIT":
			if len(lineSplit) > 1 {
				fmt.Fprintf(connection, "501 Syntax error in parameters or arguments.\r\n")
			} else {
				fmt.Fprintf(connection, "221 Service closing control connection.\r\n")
				quit = true
			}
		default:
			fmt.Fprintf(connection, "500 Syntax error, command unrecognized.\r\n")
		}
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
