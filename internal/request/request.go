package request

import (
	"fmt"
	"io"
	"strings"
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

type Request struct {
	RequestLine RequestLine
	status      int
}

func (r *Request) parse(data []byte) (int, error) {
	rq, consumedBytes, err := parseRequestLine(data)
	if err != nil {
		return 0, err
	}

	if consumedBytes != 0 {
		r.RequestLine = *rq
		r.status = 1
		return consumedBytes, nil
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

	for {
		n, err := reader.Read(b)
		if err != nil {
			return nil, err
		}

		// fmt.Println("Read N bytes: ", n)

		sb += string(b[:n])

		r := Request{}
		readBytes, err := r.parse([]byte(sb))
		if err != nil {
			return nil, err
		}

		if r.status == 1 {
			return &r, nil
		}

		if readBytes != 0 {
			sb = sb[readBytes:]
		}
	}

}
