package client

import (
	"net"
	"log"
	"fmt"
	"application-protocol/protocol"
)


func RunClient(){
	dialer, err := net.Dial("tcp", "127.0.0.1:8090")

	if err != nil {
		nErr, ok := err.(net.Error)

		if ok && !nErr.Timeout() {
			log.Fatalf("Could not reach server: %v", err)
		} else {
			log.Fatalf("An error occured: %v", err)
		}
		
	}

		func (c net.Conn){
			defer c.Close()
			payload := protocol.Binary("Hello world, this is a binary\n")
			
			_, err := payload.WriteTo(c)

			if err != nil {
				nErr, ok := err.(net.Error)
				if ok && !nErr.Timeout() {
					log.Fatalf("Timeout when sending data: %v", err)
				} else {
					log.Fatalf("An error occured when sending data: %v", err)
				}

				return
			}

			fmt.Print("Sent data to localhost:8090: ", payload)		
			
		}(dialer)
	
}