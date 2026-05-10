package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/givek/httpfromtcp/internal/headers"
)

type StatusCode int

var (
	Ok          StatusCode = 200
	BadRequest  StatusCode = 400
	ServerError StatusCode = 500
)

func GetDefaultHeaders(contentLen int) headers.Headers {
	m := make(map[string]string)

	m["Content-Length"] = strconv.Itoa(contentLen)
	m["Connection"] = "close"
	m["Content-Type"] = "text/plain"

	return m
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for k, v := range headers {
		h := k + ": " + v + "\r\n"
		_, err := w.Write([]byte(h))
		if err != nil {
			return err
		}
	}

	end := "\r\n"
	_, err := w.Write([]byte(end))

	return err
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {

	sl := "HTTP/1.1 "

	switch statusCode {
	case Ok:
		sl += "200 OK"
	case BadRequest:
		sl += "400 Bad Request"
	case ServerError:
		sl += "500 Internal Server Error"
	default:
		return fmt.Errorf("Unsupported HTTP status code.")
	}

	sl += "\r\n"

	_, err := w.Write([]byte(sl))
	if err != nil {
		return err
	}

	return nil
}
