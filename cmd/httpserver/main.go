package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/givek/httpfromtcp/internal/headers"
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

	if r.RequestLine.RequestTarget == "/video" {
		err := w.WriteStatusLine(response.BadRequest)
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write Status line\n",
			}
		}

		rh, err := os.ReadFile("/home/givek/Dev/httpfromtcp/assets/vim.mp4")
		if err != nil {
			fmt.Println("Failed to load video: ", err)
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to read video\n",
			}
		}

		h := response.GetDefaultHeaders(len(rh))
		h["Content-Type"] = "video/mp4"

		err = w.WriteHeaders(h)
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write headers\n",
			}
		}

		_, err = w.WriteBody(rh)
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

	if strings.HasPrefix(r.RequestLine.RequestTarget, "/httpbin/") {
		err := w.WriteStatusLine(response.Ok)
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write Status line\n",
			}
		}

		h := response.GetDefaultHeaders(0)
		h["Content-Type"] = "text/html"
		h["Transfer-Encoding"] = "chunked"
		h["Trailer"] = "X-Content-SHA256, X-Content-Length"
		delete(h, "Content-Length")

		err = w.WriteHeaders(h)
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to write headers\n",
			}
		}

		l := strings.TrimPrefix(r.RequestLine.RequestTarget, "/httpbin/")

		u := "https://httpbin.org/" + l

		fmt.Println("URL: ", u)

		resp, err := http.Get(u)
		if err != nil {
			return &server.HandlerError{
				Status:  response.ServerError,
				Message: "Failed to get from httpbin\n",
			}
		}

		var fullBody []byte
		buff := make([]byte, 1024)
		for {
			n, err := resp.Body.Read(buff)

			// 1. Process any data returned, even if an error (like EOF) accompanied it
			if n > 0 {
				fmt.Printf("DEBUG: Sliced length passing to chunker: %d (Hex: %X)\n", len(buff[:n]), len(buff[:n]))
				_, writeErr := w.WriteChunkedBody(buff[:n])
				fullBody = append(fullBody, buff[:n]...)
				if writeErr != nil {
					return &server.HandlerError{
						Status:  response.ServerError,
						Message: "Failed to write response body\n",
					}
				}
			}

			// 2. Now check if we are finished
			if err == io.EOF {
				_, err = w.WriteChunkedBodyDone()
				if err != nil {
					return &server.HandlerError{
						Status:  response.ServerError,
						Message: "Failed to write done body\n",
					}
				}

				t := headers.NewHeaders()
				t["X-Content-SHA256"] = fmt.Sprintf("%x", sha256.Sum256(fullBody))
				t["X-Content-Length"] = strconv.Itoa(len(fullBody))

				err = w.WriteTrailers(t)
				if err != nil {
					return &server.HandlerError{
						Status:  response.ServerError,
						Message: "Failed to write trailers\n",
					}
				}

				return nil // Safe exit
			}

			if err != nil {
				return &server.HandlerError{
					Status:  response.ServerError,
					Message: "Failed to read response body\n",
				}
			}
		}

		// for {
		// 	n, err := resp.Body.Read(buff)
		// 	if err == io.EOF {
		// 		_, err = w.WriteChunkedBodyDone()
		// 		if err != nil {
		// 			return &server.HandlerError{
		// 				Status:  response.ServerError,
		// 				Message: "Failed to write done body\n",
		// 			}
		// 		}
		//
		// 		t := headers.NewHeaders()
		// 		t["X-Content-SHA256"] = fmt.Sprintf("%x", sha256.Sum256(fullBody))
		// 		t["X-Content-Length"] = strconv.Itoa(len(fullBody))
		//
		// 		err = w.WriteTrailers(t)
		// 		if err != nil {
		// 			return &server.HandlerError{
		// 				Status:  response.ServerError,
		// 				Message: "Failed to write trailers\n",
		// 			}
		// 		}
		//
		// 		return nil
		// 	}
		// 	if err != nil {
		// 		return &server.HandlerError{
		// 			Status:  response.ServerError,
		// 			Message: "Failed to read response body\n",
		// 		}
		// 	}
		//
		// 	fmt.Printf("%v - %v", n, string(buff[:n]))
		//
		// 	_, err = w.WriteChunkedBody(buff[:n])
		// 	fullBody = append(fullBody, buff[:n]...)
		// 	if err != nil {
		// 		return &server.HandlerError{
		// 			Status:  response.ServerError,
		// 			Message: "Failed to write response body\n",
		// 		}
		// 	}
		// }

		// _, err = w.WriteBody([]byte(rh))
		// if err != nil {
		// 	return &server.HandlerError{
		// 		Status:  response.ServerError,
		// 		Message: "Failed to write body\n",
		// 	}
		// }

		// return &server.HandlerError{
		// 	Status:  response.BadRequest,
		// 	Message: "Your problem is not my problem\n",
		// }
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
