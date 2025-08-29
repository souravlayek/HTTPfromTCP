package response

import (
	"io"
	"strconv"

	"github.com/souravlayek/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	HTTP200 StatusCode = 200
	HTTP400 StatusCode = 400
	HTTP500 StatusCode = 500
)

func (s StatusCode) String() string {
	return strconv.Itoa(int(s))
}
func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	switch statusCode {
	case HTTP200:
		_, err := w.Write([]byte("HTTP/1.1 200 OK\r\n"))
		return err
	case HTTP400:
		_, err := w.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		return err
	case HTTP500:
		_, err := w.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
		return err
	default:
		_, err := w.Write([]byte("HTTP/1.1 200 OK\r\n"))
		return err
	}
}
func GetDefaultHeaders(contentLen int) headers.Headers {
	return headers.Headers{
		"Content-Type":   "text/plain",
		"Content-Length": strconv.Itoa(contentLen),
		"Connection":     "close",
	}
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for k, v := range headers {
		_, err := w.Write([]byte(k + ": " + v + "\r\n"))
		if err != nil {
			return err
		}
	}
	_, err := w.Write([]byte("\r\n"))
	return err
}
