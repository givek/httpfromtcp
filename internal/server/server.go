package server

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync/atomic"

	"github.com/givek/httpfromtcp/internal/request"
	"github.com/givek/httpfromtcp/internal/response"
)

type HandlerError struct {
	Status  response.StatusCode
	Message string
}

func (h *HandlerError) Write(w io.Writer) error {
	err := response.WriteStatusLine(w, h.Status)
	if err != nil {
		return err
	}

	headers := response.GetDefaultHeaders(len(h.Message))
	err = response.WriteHeaders(w, headers)
	if err != nil {
		return err
	}

	w.Write([]byte(h.Message))

	return nil
}

type Handler func(w response.Writer, req *request.Request) *HandlerError

type Server struct {
	Listner  net.Listener
	isClosed *atomic.Bool
}

func (s *Server) Close() error {
	s.isClosed.Store(true)
	return s.Listner.Close()
}

func (s *Server) handle(conn net.Conn, handler Handler) error {
	defer conn.Close()
	req, err := request.RequestFromReader(conn)
	if err != nil {
		return err
	}

	buf := bytes.NewBuffer([]byte{})
	w := response.NewWriter(buf)

	handerErr := handler(*w, req)
	if handerErr != nil {
		handerErr.Write(conn)
		return nil
	}

	err = response.WriteStatusLine(conn, 200)
	if err != nil {
		return err
	}

	headers := response.GetDefaultHeaders(buf.Len())
	err = response.WriteHeaders(conn, headers)
	if err != nil {
		return err
	}

	_, err = buf.WriteTo(conn)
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

	return err
}

func (s *Server) listen(h Handler) error {

	fmt.Println("[0] listen start")

	for {
		if s.isClosed.Load() {
			fmt.Println("Cannot listen on closed server")
			return nil
		}

		conn, err := s.Listner.Accept()
		if err != nil {
			return err
		}
		go func() {
			s.handle(conn, h)
		}()
	}

}

func Serve(port int, handler Handler) (*Server, error) {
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

	go s.listen(handler)

	return &s, nil
}
