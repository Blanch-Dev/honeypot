package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

func showStats(path string) {
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("There was an error with the log file")
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var log connectionData
		json.Unmarshal([]byte(scanner.Text()), &log)

		if log.CommandUsed == "PASS" {
			fmt.Println(log.ConnectionTime.Format(time.RFC3339) + " > User: " + log.User + " Password: " + log.Password + " IP: " + log.Addr)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("There was an error during the reading of the log file")
	}
}

