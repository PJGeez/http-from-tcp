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
	defer f.Close()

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

}
