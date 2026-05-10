package main

import (
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/givek/httpfromtcp/internal/request"
	"github.com/givek/httpfromtcp/internal/response"
	"github.com/givek/httpfromtcp/internal/server"
)

const port = 42069

func h(w io.Writer, r *request.Request) *server.HandlerError {
	if r.RequestLine.RequestTarget == "/yourproblem" {
		return &server.HandlerError{
			Status:  response.BadRequest,
			Message: "Your problem is not my problem\n",
		}
	}

	if r.RequestLine.RequestTarget == "/myproblem" {
		return &server.HandlerError{
			Status:  response.ServerError,
			Message: "Woopsie, my bad\n",
		}
	}

	return &server.HandlerError{
		Status:  response.Ok,
		Message: "All good, frfr\n",
	}
}

func main() {
	server, err := server.Serve(port, h)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
