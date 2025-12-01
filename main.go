package main

import "deiredis/internal/server"

func main() {
	sev := server.NewRedisServer("localhost", 6379)
	sev.Start()
}
