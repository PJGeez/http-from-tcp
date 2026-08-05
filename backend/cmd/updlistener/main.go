package main

import (
	"fmt"
	"os"
	"net"
	"bufio"
	"log"
)

func main(){
	addr, err := net.ResolveUDPAddr("udp", "localhost:42096")
	if err != nil {
            log.Fatalf("Error resolving UDP address: %v", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Fatalf("Error dialing UDP: %v", err)
	}
	defer conn.Close()


	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")

		line, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Error reading input: %v", err)
            continue
		}

		_, err = conn.Write([]byte(line))
		if err != nil {
			log.Printf("Error sending UDP packet: %v", err)
		}
	}
}
