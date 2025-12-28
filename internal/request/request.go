package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/bohdan-perekhrest/httpfromtcp/internal/headers"
)

const bufSize = 1024
var crlf = []byte("\r\n")
const spaceSep = " "

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type StateStatus string

const (
	StateInitialized StateStatus = "init"
	StateHeaders StateStatus = "headers"
	StateBody StateStatus = "body"
	StateDone StateStatus = "done"
)

type Request struct {
	RequestLine *RequestLine
	State	      StateStatus
	Headers     *headers.Headers
	Body        string
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0

outer:
	for {
		currentData := data[read:]

		switch r.State {
		case StateInitialized:
			rl, n, err := parseRequestLine(currentData)
			if err != nil {
				return 0, err
			}
			if n == 0 {
				break outer
			}

			read += n+len(crlf)
			r.RequestLine = rl
			r.State = StateHeaders
		case StateHeaders:
			n, done, err := r.Headers.Parse(currentData)
			if err != nil {
				return 0, err
			}
			read += n
			if done {
				r.State = StateBody
			}
			if n == 0 {
				break outer
			}
		case StateBody:
			length, _ := strconv.Atoi(r.Headers.Get("content-length"))
			if length == 0 {
				r.State = StateDone
				break outer
			}

			if len(currentData) < length {
				break outer
			}

			r.Body += string(currentData)
			read += length
			if len(r.Body) != length {
				return 0, fmt.Errorf("Mismatched length between 'Content-Type' field-value and actual body length")
			}

			if len(r.Body) == length {
				r.State = StateDone
			}
		case StateDone:
			break outer
		default:
			panic("Something went wrong")
		}
	}

	return read, nil
}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	read := bytes.Index(data, crlf)
	if read == -1 {
		return nil, 0, nil
	}

	parts := bytes.Split(data[:read], []byte(spaceSep))
	if len(parts) != 3 {
		return nil, 0, fmt.Errorf("Reuqest-Line: Malforced request-line")
	}

	method := string(parts[0])
	requestTarget := string(parts[1])
	httpVersion := strings.Split(string(parts[2]), "/")[1]

	for _, letter := range method {
		if !(letter >= 'A' && letter <= 'Z') {
			return nil, 0, fmt.Errorf("Request-Line: Method should contain only uppercase letters")
		}
	}

	if httpVersion != "1.1" {
		return nil, 0, fmt.Errorf("Request-Line: HTTP Version must be '1.1'")
	}

	rl := &RequestLine{
		HttpVersion: httpVersion,
		RequestTarget: requestTarget,
		Method: method,
	}
	return rl, read, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := &Request{
		State: StateInitialized,
		Headers: headers.NewHeaders(),
	}
	buf := make([]byte, bufSize, bufSize)
	bufIdx := 0
	for request.State != StateDone {
		readN, err := reader.Read(buf[bufIdx:])
		bufIdx += readN
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		n, err := request.parse(buf[:bufIdx])
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		if n != 0 {
			copy(buf, buf[n:bufIdx])
			bufIdx -= n
		}
	}

	return request, nil
}
