package main

import (
	"fmt"
	"io"
	"os"
)

func main() {

	f, err := os.Open("./messages.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	buf := make([]byte, 8)

	for {
		n, err := f.Read(buf)
		if err == io.EOF && n == 0 {
			break
		}
		if err != nil {
			panic(err)
		}

		fmt.Printf("read: %s\n", buf)
	}

}
