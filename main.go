package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	//	fmt.Println("I hope I get the job!")
	f, err := os.Open("messages.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	linesCh := getLinesChannel(f)

	for lines := range linesCh {
		fmt.Printf("read: %s\n", lines)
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
					fmt.Printf("read: %s\n", line)
					currLine = ""
				}

				currLine += parts[len(parts)-1]
			}

			if err != nil {
				if err == io.EOF {
					break
				}
				fmt.Printf("Errorreading the file: %v\n", err)
				os.Exit(1)
			}
		}

		if currLine != "" {
			ch <- currLine
		}
	}()
	return ch
}
