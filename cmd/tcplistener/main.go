package main

import (
	"fmt"
	"github.com/givek/httpfromtcp/internal/request"
	"net"
)

// func getLinesChannel(f io.ReadCloser) <-chan string {
//
// 	ch := make(chan string)
//
// 	buf := make([]byte, 8)
//
// 	line := ""
//
// 	go func() {
// 		defer f.Close()
// 		defer close(ch)
// 		for {
// 			n, err := f.Read(buf)
// 			if err == io.EOF && n == 0 {
// 				break
// 			}
// 			if err != nil {
// 				panic(err)
// 			}
//
// 			lines := strings.Split(string(buf[:n]), "\n")
//
// 			if len(lines) == 1 {
// 				line += lines[0]
// 				continue
// 			}
//
// 			for _, v := range lines[:len(lines)-1] {
//
// 				line += v
//
// 				ch <- line
//
// 				line = ""
//
// 			}
//
// 			line = lines[len(lines)-1]
//
// 		}
// 	}()
//
// 	return ch
//
// }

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

		req, err := request.RequestFromReader(conn)
		if err != nil {
			panic(err)
		}

		fmt.Println("Request line:")
		fmt.Println("- Method: ", req.RequestLine.Method)
		fmt.Println("- Target: ", req.RequestLine.RequestTarget)
		fmt.Println("- Version: ", req.RequestLine.HttpVersion)

		fmt.Println("Headers:")
		for k, v := range req.Headers {
			fmt.Printf("- %v: %v\n", k, v)
		}

		fmt.Println("Body")
		fmt.Println(string(req.Body))

		fmt.Println("Connection closed.")
	}

}
