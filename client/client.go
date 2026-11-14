package client

import (
	"net"
	"log"
	"fmt"
	"bytes"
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

	go func (){

		go func (c net.Conn){
			defer c.Close()
			payload := bytes.Repeat([]byte{0x41}, 1024)

			for {
				n, err := c.Write(payload)

				if err != nil {
					nErr, ok := err.(net.Error)
					if ok && !nErr.Timeout() {
						log.Fatalf("Timeout when sending data: %v", err)
					} else {
						log.Fatalf("An error occured when sending data: %v", err)
					}

					return
				}

				fmt.Printf("Sent data to localhost:8090: %q", payload[:n])		
			}
		}(dialer)
	}()

	
}