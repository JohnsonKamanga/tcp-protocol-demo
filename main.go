package main

import (
	"application-protocol/client"
	"application-protocol/server"
	"os"
	"log"
	"fmt"
)

func main(){
	if len(os.Args) < 2 {
		log.Fatal("Invalid amount of arguments")
		return
	}
	
	command := os.Args[0]

	if command != "./tcp-run" {
		log.Fatal("Invalid command: ", command)
		return
	}

	nodeType := os.Args[1]

	if nodeType != "client" && nodeType != "server" {
		log.Fatal("Invalid tcp node type: ", command)
		return
	}

	fmt.Println("Starting tcp ", nodeType)

	switch nodeType {
	case "client":
		client.RunClient()
	case "server":
		server.RunServer()
	}


}