package request

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/givek/httpfromtcp/internal/headers"
)

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}

func parseRequestLine(req []byte) (*RequestLine, int, error) {
	reqTxtSplit := strings.Split(string(req), "\r\n")
	if len(reqTxtSplit) < 1 || !strings.Contains(string(req), "\r\n") {
		// This means we more data before we can parse the req line
		return nil, 0, nil
	}

	reqLine := reqTxtSplit[0]

	reqLineSplit := strings.Split(reqLine, " ")
	if len(reqLineSplit) != 3 {
		return nil, 0, fmt.Errorf("Invalid HTTP request line")
	}

	httpVerSplit := strings.Split(reqLineSplit[2], "/")
	if len(httpVerSplit) != 2 || httpVerSplit[1] != "1.1" {
		return nil, 0, fmt.Errorf("Invalid HTTP version")
	}

	rq := RequestLine{
		Method:        reqLineSplit[0],
		RequestTarget: reqLineSplit[1],
		HttpVersion:   httpVerSplit[1],
	}

	return &rq, len(reqLine), nil
}

var (
	requestStateInitialized    = 0
	requestStateParsingHeaders = 2
	requestStateParsingBody    = 3
	requestStateDone           = 4
)

type Request struct {
	RequestLine RequestLine
	status      int
	Headers     headers.Headers
	Body        []byte
}

func (r *Request) parse(data []byte) (int, error) {
	if r.status == requestStateInitialized {
		rq, consumedBytes, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}

		if consumedBytes != 0 {
			r.RequestLine = *rq
			r.status = requestStateParsingHeaders
			return consumedBytes + 2, nil
		}
	}

	if r.status == requestStateParsingHeaders {
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}

		if done {
			r.status = requestStateParsingBody
			_, exists := r.Headers.Get("Content-Length")
			if !exists {
				r.status = requestStateDone
			}
			return n, nil
		}

		return n, nil
	}

	if r.status == requestStateParsingBody {
		clh, exists := r.Headers.Get("Content-Length")
		if !exists {
			r.status = requestStateDone
			return 0, nil
		}

		cl, err := strconv.Atoi(clh)
		if err != nil {
			return 0, err
		}

		if cl < len(data) {
			return 0, fmt.Errorf("Lenght of body is more than the content-length header value")
		}

		if cl > len(data) {
			return 0, nil
		}

		r.status = requestStateDone
		r.Body = data

		return len(data), nil
	}

	return 0, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	// req, err := io.ReadAll(reader)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// rq, consumedBytes, err := parseRequestLine(req)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// fmt.Println("Consumed bytes: ", consumedBytes)
	//
	// return &Request{RequestLine: *rq}, nil

	b := make([]byte, 8)

	sb := ""

	r := Request{status: requestStateInitialized}
	for {
		if !strings.Contains(sb, "\r\n") {
			n, err := reader.Read(b)
			if err != nil {
				return nil, err
			}

			sb += string(b[:n])
		}

		readBytes, err := r.parse([]byte(sb))
		if err != nil {
			return nil, err
		}

		if r.status == requestStateDone {
			return &r, nil
		}

		if readBytes != 0 {
			sb = sb[readBytes:]
		}

	}

}
