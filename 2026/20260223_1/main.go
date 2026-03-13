package main

import "fmt"

func main() {
	var serverName string = "Debian-Alpha"
	var uptimeDays int = 14

	activeUsers := 5
	isOnline := true

	fmt.Printf("Server: %s | Online: %t | Uptime: %days | Users: %d\n", serverName, isOnline, uptimeDays, activeUsers)

}
