package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"net"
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
		linesCh := getLinesChannel(conn)
		for lines := range linesCh {
			fmt.Println(lines)
		}

		fmt.Println("connection closed")
	}

}

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)

	go func() {
		defer f.Close()
		defer close(ch)

		buf := make([]byte, 8)
		currLine := ""

		for {
			n, err := f.Read(buf)

			if n > 0 {
				parts := strings.Split(string(buf[:n]), "\n")

				for i := 0; i < len(parts)-1; i++ {
					line := currLine + parts[i]
					ch <- line
					currLine = ""
				}

				currLine += parts[len(parts)-1]
			}

			if err != nil {
				break
			}
		}

		if currLine != "" {
			ch <- currLine
		}
	}()
	return ch
}
