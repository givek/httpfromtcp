package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {

	ch := make(chan string)

	buf := make([]byte, 8)

	line := ""

	go func() {
		defer f.Close()
		defer close(ch)
		for {
			n, err := f.Read(buf)
			if err == io.EOF && n == 0 {
				break
			}
			if err != nil {
				panic(err)
			}

			lines := strings.Split(string(buf[:n]), "\n")

			if len(lines) == 1 {
				line += lines[0]
				continue
			}

			for _, v := range lines[:len(lines)-1] {

				line += v

				ch <- line

				line = ""

			}

			line = lines[len(lines)-1]

		}
	}()

	return ch

}

func main() {

	f, err := os.Open("./messages.txt")
	if err != nil {
		panic(err)
	}
	// defer f.Close()

	msgChan := getLinesChannel(f)

	for msg := range msgChan {
		fmt.Println("read: ", msg)
	}

	// buf := make([]byte, 8)
	//
	// line := ""
	//
	// for {
	// 	n, err := f.Read(buf)
	// 	if err == io.EOF && n == 0 {
	// 		break
	// 	}
	// 	if err != nil {
	// 		panic(err)
	// 	}
	//
	// 	lines := strings.Split(string(buf[:n]), "\n")
	//
	// 	if len(lines) == 1 {
	// 		line += lines[0]
	// 		continue
	// 	}
	//
	// 	for _, v := range lines[:len(lines)-1] {
	//
	// 		line += v
	//
	// 		fmt.Printf("read: %s\n", line)
	//
	// 		line = ""
	//
	// 	}
	//
	// 	line = lines[len(lines)-1]
	//
	// }

}
