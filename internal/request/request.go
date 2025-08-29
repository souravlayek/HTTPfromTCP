package request

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/souravlayek/httpfromtcp/internal/headers"
)

const maxBufferSize int = 8
const crlf = "\r\n"

type ParsingState int

const (
	requestStateInitialized ParsingState = iota
	requestStateParsingHeaders
	requestStateParsingBody
	requestStateDone
)

var stateNames = map[ParsingState]string{
	requestStateInitialized:    "initialized",
	requestStateParsingHeaders: "parsing headers",
	requestStateParsingBody:    "parsing body",
	requestStateDone:           "done",
}

func (s ParsingState) String() string {
	return stateNames[s]
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}
type Request struct {
	RequestLine   RequestLine
	Headers       headers.Headers
	Body          []byte
	state         ParsingState
	contentLength int
}

func isAllCaps(s string) bool {
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func (r *Request) parse(data []byte) (int, error) {

	if r.state == requestStateInitialized {
		consumed, err := r.parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if consumed != 0 {
			r.state = requestStateParsingHeaders
			return consumed, nil
		}
	} else if r.state == requestStateParsingHeaders {
		consumed, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if consumed == 0 {
			return 0, nil
		}
		if done {
			if val, exist := r.Headers["content-length"]; exist && val != "" {
				r.contentLength, _ = strconv.Atoi(r.Headers["content-length"])
				r.state = requestStateParsingBody
				return consumed, nil
			}

			r.state = requestStateDone
			return consumed, nil
		}
		return consumed, nil

	} else if r.state == requestStateParsingBody {
		consumed, err := r.parseBody(data)
		if err != nil {
			return 0, err
		}
		if consumed == 0 {
			return 0, nil
		}
		if len(r.Body) < r.contentLength {
			return consumed, nil
		}
		r.state = requestStateDone
		return consumed, nil
	} else {
		return 0, fmt.Errorf("parse already complete")
	}
	return 0, nil
}

func (r *Request) parseBody(data []byte) (int, error) {
	r.Body = append(r.Body, data...)
	return len(data), nil
}

func (r *Request) parseRequestLine(httpRawRequest []byte) (int, error) {
	endIdx := strings.Index(string(httpRawRequest), crlf)
	if endIdx == -1 {
		return 0, nil // Need to wait for more data
	}
	line := string(httpRawRequest[:endIdx])

	requestLineParts := strings.Split(line, " ")
	if len(requestLineParts) != 3 {
		return 0, fmt.Errorf("invalid request line: %s", line)
	}
	httpVersion := strings.Replace(requestLineParts[2], "HTTP/", "", 1)
	if httpVersion == "" || httpVersion != "1.1" {
		return 0, fmt.Errorf("invalid request line: %s", line)
	}

	method := requestLineParts[0]

	if !isAllCaps(method) {
		return 0, fmt.Errorf("invalid request line: %s", line)
	}

	r.RequestLine = RequestLine{
		HttpVersion:   httpVersion,
		RequestTarget: requestLineParts[1],
		Method:        method,
	}
	return endIdx + 2, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := &Request{
		Headers: headers.NewHeaders(),
	}
	request.state = requestStateInitialized
	readToIndex := 0
	buffer := make([]byte, maxBufferSize)
	for request.state != requestStateDone {
		if readToIndex == len(buffer) {
			newBuf := make([]byte, len(buffer)*2)
			copy(newBuf, buffer[:readToIndex])
			buffer = newBuf
		}
		numOfBytesRead, err := reader.Read(buffer[readToIndex:])
		if err == io.EOF {
			if readToIndex != 0 {
				request.Body = append(request.Body, buffer[:readToIndex-2]...)
			}
			if request.contentLength != 0 && len(request.Body) != request.contentLength {
				return nil, fmt.Errorf("invalid content length: %d, body length: %d", request.contentLength, len(request.Body))
			}
			request.state = requestStateDone
			break
		}
		if err != nil {
			return nil, err
		}
		readToIndex += numOfBytesRead
		consumed, err := request.parse(buffer[:readToIndex])
		if err != nil {
			return nil, err
		}
		if consumed > 0 {
			copy(buffer, buffer[consumed:readToIndex])
			if string(buffer[consumed:readToIndex]) == crlf {
				request.Body = append(request.Body, buffer[:consumed]...)
				if request.contentLength != 0 && len(request.Body) != request.contentLength {
					return nil, fmt.Errorf("invalid content length: %d, body length: %d", request.contentLength, len(request.Body))
				}
				request.state = requestStateDone
			}
			readToIndex -= consumed
		}
	}
	// 	fmt.Println(request.state)
	// 	fmt.Printf(`Request line:
	// - Method: %s
	// - Target: %s
	// - Version: %s`, request.RequestLine.Method, request.RequestLine.RequestTarget, request.RequestLine.HttpVersion)
	// 	fmt.Print("\nHeaders:")
	// 	for k, v := range request.Headers {
	// 		fmt.Printf("\n- %s: %s", k, v)
	// 	}
	// 	fmt.Println("\n Body: \n", string(request.Body))
	return request, nil
}
