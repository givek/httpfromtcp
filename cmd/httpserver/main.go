package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/givek/httpfromtcp/internal/request"
	"github.com/givek/httpfromtcp/internal/response"
	"github.com/givek/httpfromtcp/internal/server"
)

const port = 42069

func h(w response.Writer, r *request.Request) *server.HandlerError {
	if r.RequestLine.RequestTarget == "/yourproblem" {
		err := w.WriteStatusLine(response.BadRequest)
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write Status line\n",
			}
		}

		rh := `<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`

		h := response.GetDefaultHeaders(len(rh))
		h["Content-Type"] = "text/html"

		err = w.WriteHeaders(h)
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write headers\n",
			}
		}

		_, err = w.WriteBody([]byte(rh))
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write body\n",
			}
		}

		// return &server.HandlerError{
		// 	Status:  response.BadRequest,
		// 	Message: "Your problem is not my problem\n",
		// }

		return nil
	}

	if r.RequestLine.RequestTarget == "/myproblem" {
		err := w.WriteStatusLine(response.BadRequest)
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write Status line\n",
			}
		}

		rh := `<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`

		h := response.GetDefaultHeaders(len(rh))
		h["Content-Type"] = "text/html"

		err = w.WriteHeaders(h)
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write headers\n",
			}
		}

		_, err = w.WriteBody([]byte(rh))
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write body\n",
			}
		}

		// return &server.HandlerError{
		// 	Status:  response.BadRequest,
		// 	Message: "Your problem is not my problem\n",
		// }

		return nil
	}

	err := w.WriteStatusLine(response.Ok)
	if err != nil {
		return &server.HandlerError{
			Status:  response.ServerError,
			Message: "Failed to write Status line\n",
		}
	}

	rh := `<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>
`

	h := response.GetDefaultHeaders(len(rh))
	h["Content-Type"] = "text/html"

	err = w.WriteHeaders(h)
	if err != nil {
		return &server.HandlerError{
			Status:  response.ServerError,
			Message: "Failed to write headers\n",
		}
	}

	_, err = w.WriteBody([]byte(rh))
	if err != nil {
		return &server.HandlerError{
			Status:  response.ServerError,
			Message: "Failed to write body\n",
		}
	}

	// return &server.HandlerError{
	// 	Status:  response.BadRequest,
	// 	Message: "Your problem is not my problem\n",
	// }

	return nil

	// return &server.HandlerError{
	// 	Status:  response.Ok,
	// 	Message: "All good, frfr\n",
	// }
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
