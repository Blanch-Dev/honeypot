package main

import (
	"fmt"
	"net"
	"os"
)

func main() {

	logFile.path = "logs.json"

	if len(os.Args) > 1 {
		// When we have as args stats
		if os.Args[1] == "stats" {
			showStats(logFile.path)
		}
	} else {
		// The real main program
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
}
