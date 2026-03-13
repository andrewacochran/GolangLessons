package main

import (
	"fmt"
	"time"
)

func main() {
	serverStatus := "offline"

	if serverStatus == "online" {
		fmt.Println("System is running.")
	} else {
		fmt.Println("Warning. System is down.")
	}

	for attempt := 1; attempt <= 3; attempt++ {
		fmt.Println("Restart attempt %d...\n", attempt)

		time.Sleep(1 * time.Second)
	}

	fmt.Println("Sequence complete.")

}
