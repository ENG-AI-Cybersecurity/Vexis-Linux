package main

import (
	"fmt"
	"log"

	"vexis-linux/internal/daemon"
)

func main() {
	fmt.Println("Starting VEXIS Daemon...")
	if err := daemon.Run(); err != nil {
		log.Fatalf("Daemon failure: %v", err)
	}
}
