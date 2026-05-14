package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/givek/httpfromtcp/internal/headers"
)

type WriteState int

const (
	StateInitial WriteState = iota
	StateStatusLine
	StateHeaders
	StateBody
)

type Writer struct {
	w     io.Writer
	state WriteState
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{state: StateInitial, w: w}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w == nil {
		return fmt.Errorf("Cannot write to nil writer")
	}
	if w.state != StateInitial {
		return fmt.Errorf("invalid state: expected StateInitial, got %d", w.state)
	}

	WriteStatusLine(w.w, statusCode)

	w.state = StateStatusLine

	return nil
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w == nil {
		return fmt.Errorf("Cannot write to nil writer")
	}
	if w.state != StateStatusLine {
		return fmt.Errorf("invalid state: expected StateStatusLine, got %d", w.state)
	}

	WriteHeaders(w.w, headers)

	w.state = StateHeaders

	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w == nil {
		return 0, fmt.Errorf("Cannot write to nil writer")
	}
	if w.state != StateHeaders {
		return 0, fmt.Errorf("invalid state: expected StateStatusLine, got %d", w.state)
	}

	n, err := w.w.Write(p)
	if err != nil {
		return 0, err
	}

	w.state = StateBody

	return n, nil
}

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
