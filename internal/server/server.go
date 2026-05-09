package server

import (
	"fmt"
	"github.com/givek/httpfromtcp/internal/response"
	"net"
	"strconv"
	"sync/atomic"
)

type Server struct {
	Listner  net.Listener
	isClosed *atomic.Bool
}

func (s *Server) Close() error {
	s.isClosed.Store(true)
	return s.Listner.Close()
}

func (s *Server) handle(conn net.Conn) error {

	buf := make([]byte, 1024)
	_, err := conn.Read(buf)
	if err != nil {
		return err
	}

	err = response.WriteStatusLine(conn, 200)
	if err != nil {
		return err
	}

	headers := response.GetDefaultHeaders(0)
	err = response.WriteHeaders(conn, headers)
	if err != nil {
		return err
	}

	// // Content-Length 12 matches "Hello World!"
	// resStr := "HTTP/1.1 200 OK\r\n" +
	// 	"Content-Type: text/plain\r\n" +
	// 	"Content-Length: 13\r\n" +
	// 	"\r\n" +
	// 	"Hello World!\n"

	// _, err = conn.Write([]byte(resStr))

	defer conn.Close()
	return err
}

func (s *Server) listen() error {
	if s.isClosed.Load() {
		fmt.Println("Cannot listen on closed server")
		return nil
	}

	fmt.Println("[0] listen start")

	for {
		conn, err := s.Listner.Accept()
		if err != nil {
			return err
		}
		go func() {
			s.handle(conn)
		}()
	}

}

func Serve(port int) (*Server, error) {
	listner, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, err
	}

	var b atomic.Bool
	b.Store(false)
	s := Server{
		Listner:  listner,
		isClosed: &b,
	}

	s.listen()

	return &s, nil
}
