package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"net"
	"os"
)

func main() {
	listner, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Printf("Connection error: %s\n", err)
		os.Exit(1)
	}

	defer listner.Close()

	for {
		conn, err := listner.Accept()
		if err != nil {
			fmt.Printf("Connection error: %s\n", err)
			continue
		}

		fmt.Println("connection accepted")

		req, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Printf("Error parsing request: %v\n", err)
			conn.Close()
			continue
		}

		fmt.Printf("Request line:\n- Method: %s\n- Target: %s\n- Version: %s\n",
			req.RequestLine.Method,
			req.RequestLine.RequestTarget,
			req.RequestLine.HttpVersion,
		)

		conn.Close()
		fmt.Println("connection closed")
	}

}
