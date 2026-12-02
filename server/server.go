package server

import (
	"net"
	"log"
	"io"
	"fmt"
	"application-protocol/protocol"
)

func createServer() (net.Listener, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:8090")

	if err != nil {
		log.Fatalf("Failed to bind to localhost:8090 %v", err)

		return nil, err
	}

	return listener, nil
	
}

func handleConnection(c net.Conn){
			defer c.Close()
			
			for {
				payload, err := protocol.Decode(c)

				if err != nil {
					if err != io.EOF {
						log.Fatalf("An error occured when reading data from connection: %v", err)
					}

					return
				}

				fmt.Print("Recived data from connection: ", payload)		
			}
		}

func RunServer(){
	server, err := createServer()


	if err != nil { //some error occured. createServer logs the error
		return
	}

	defer server.Close()

	for {
		conn, err := server.Accept()

		if err != nil {
			log.Fatalf("Failed to accept connection: %v", err)
			return 
		}

		go handleConnection(conn)
	}
	
}