package main

import (
	"fmt"
	"time"
)

func main() {
	servers := []string{"web-di", "db-01", "cache-01"}

	servers = append (servers, "proxy-01")

	for index, serverName := range servers {
		fmt.Printf("Beginning maintenance on %d servers...\n", len(servers)
		time.Sleep(500 * time.Millisecond)
	}

	
}