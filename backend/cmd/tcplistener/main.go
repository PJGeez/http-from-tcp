package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"net"
	"os"
	"sort"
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

		fmt.Println("Headers:")
		var keys []string

		for k:=range req.Headers {
			keys = append(keys, k)
		}

		sort.Strings(keys)

		for _, k := range keys {
			fmt.Printf("- %s: %s\n", k, req.Headers[k])
		}

		fmt.Println("Body:")
		fmt.Println(string(req.Body))

		conn.Close()
		fmt.Println("connection closed")
	}

}
