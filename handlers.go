package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// Sync for race conditions when 2 write on the same file
type SafeFile struct {
	mu   sync.Mutex
	path string
}

var logFile = &SafeFile{}

// Format to save in log file
type connectionData struct {
	User           string
	Password       string
	Addr           string
	ConnectionTime time.Time
	CommandUsed    string
}

func handleReading(connection net.Conn, deadLine time.Time, reader *bufio.Reader) (string, error) {
	// Maximum time it waits for the response
	connection.SetDeadline(deadLine)
	line, err := reader.ReadString('\n')
	if err != nil {
		fmt.Print("There was an error while getting back the message or user disconnected\r\n")
		return "", errors.New("Error in the message")
	}

	return line, nil
}

func handleUsername(connection net.Conn, username string, userData *connectionData) {
	if len(username) <= 0 {
		fmt.Fprintf(connection, "Invalid username\r\n")
	} else {
		userData.User = username
		userData.CommandUsed = "USER"
		userData.ConnectionTime = time.Now()
		saveLog(*userData)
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
		userData.CommandUsed = "PASS"
		userData.ConnectionTime = time.Now()
		saveLog(*userData)
		userData.User = ""
		userData.Password = ""
		fmt.Fprintf(connection, "530 Not logged in.\r\n")
	}
}

func saveLog(userData connectionData) {
	// The lock to see the logFile path
	logFile.mu.Lock()
	// Unlock for the next file, before the file.Close() because defer is a stack
	defer logFile.mu.Unlock()
	file, err := os.OpenFile(logFile.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		fmt.Println("There was an error with the log file")
		return
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	err = encoder.Encode(userData)
	if err != nil {
		fmt.Println("There was an error with the log file")
	}
}

func handleConnection(connection net.Conn) {
	// When the func stops it close the connection
	defer connection.Close()
	fmt.Println(connection.RemoteAddr())
	newData := connectionData{"", "", connection.RemoteAddr().String(), time.Now(), "Connection"}
	saveLog(newData)
	fmt.Println("New connection from " + newData.Addr)

	reader := bufio.NewReader(connection)

	// Ask for a user
	fmt.Fprintf(connection, "220 Service ready for new user.\r\n")

	// Condition for the user to use command QUIT
	quit := false

	for !quit {
		line, err := handleReading(connection, time.Now().Add(time.Minute), reader)
		if err != nil {
			break
		}

		// Split the input, Fields to take off the spaces and \n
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
				newData.CommandUsed = "QUIT"
				newData.ConnectionTime = time.Now()
				saveLog(newData)
				fmt.Fprintf(connection, "221 Service closing control connection.\r\n")
				quit = true
			}
		default:
			newData.CommandUsed = line
			newData.ConnectionTime = time.Now()
			saveLog(newData)
			fmt.Fprintf(connection, "500 Syntax error, command unrecognized.\r\n")
		}
	}
}
