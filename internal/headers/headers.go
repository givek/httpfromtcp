package headers

import (
	"fmt"
	"strings"
)

func isValidFieldName(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, r := range s {
		switch {
		case (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			continue
		case r == '!' || r == '#' || r == '$' || r == '%' || r == '&' || r == '\'' ||
			r == '*' || r == '+' || r == '-' || r == '.' || r == '^' || r == '_' ||
			r == '`' || r == '|' || r == '~':
			continue
		default:
			return false
		}
	}
	return true
}

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (hx *Headers) Get(key string) (string, bool) {
	hxV := *hx
	if hxV == nil {
		return "", false
	}

	v, exists := hxV[strings.ToLower(key)]
	return v, exists
}

func (hx *Headers) Parse(data []byte) (n int, done bool, err error) {

	line := string(data)

	if !strings.Contains(line, "\r\n") {
		return 0, false, nil
	}

	if strings.HasPrefix(line, "\r\n") {
		return 2, true, nil
	}

	idx := strings.Index(line, "\r\n")
	line = line[:idx]

	extra := 2

	consumedBytes := len(line) + extra
	h := strings.ToLower(strings.TrimSpace(line))

	colonIdx := strings.Index(h, ":")

	if colonIdx == -1 || strings.HasPrefix(line, " ") {
		return 0, false, fmt.Errorf("[1] Invalid header: %s", h)
	}

	headerName := h[:colonIdx]
	headerValue := h[colonIdx+1:]

	if !isValidFieldName(headerName) {
		return 0, false, fmt.Errorf("[2] Invalid header name: %s", h)
	}

	if strings.Contains(headerName, " ") {
		return 0, false, fmt.Errorf("[3] Invalid header: %s", h)
	}

	headerValueTrimmed := strings.TrimSpace(headerValue)
	v, exists := (*hx)[headerName]
	if !exists {
		if *hx == nil {
			*hx = NewHeaders()
		}
		(*hx)[headerName] = headerValueTrimmed
	} else {
		(*hx)[headerName] = v + ", " + headerValueTrimmed
	}

	return consumedBytes, false, nil
}
