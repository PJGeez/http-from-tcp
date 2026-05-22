package main

import (
	"fmt"
	"os"
	"io"
)

func main(){
//	fmt.Println("I hope I get the job!")
	f, err := os.Open("messages.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	defer f.Close()

	buf := make([]byte, 8)

	for {
		n, err := f.Read(buf)

		if n>0 {
			fmt.Printf("read: %s\n", buf[:n])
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
