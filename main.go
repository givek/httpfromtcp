package main

import (
	"fmt"
	"io"
	"net"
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

	listner, err := net.Listen("tcp", ":42068")
	if err != nil {
		panic(err)
	}
	defer listner.Close()

	for {
		conn, err := listner.Accept()
		if err != nil {
			panic(err)
		}

		fmt.Println("Connection accepted: ", conn.LocalAddr().String())

		msgChan := getLinesChannel(conn)

		for msg := range msgChan {
			fmt.Println("read: ", msg)
		}

		fmt.Println("Connection closed.")
	}

}
