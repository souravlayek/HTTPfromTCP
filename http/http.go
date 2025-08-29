package http

import (
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type HandlerFunc func(w ResponseWriter, r *BasicHTTPOptions)
type HTTPHeader map[string]string

func (h HTTPHeader) Add(key, value string) {
	h[key] = value
}

type ResponseWriter interface {
	Header() HTTPHeader
	Write([]byte) (int, error)
	WriteHeader(statusCode int)
}

type HTTPHandler struct {
	handlers map[string]HandlerFunc
	sync.RWMutex
}

var httpHandler = HTTPHandler{
	handlers: map[string]HandlerFunc{},
}

type BasicHTTPOptions struct {
	Method string
	Path   string
	Body   io.Reader
	Header HTTPHeader
}

// func NewBasicHTTPOptions(httpContent string) *BasicHTTPOptions {
// 	return &BasicHTTPOptions{
// 		Method: ,
// 		Path:   "/",
// 		Body:   httpContent,
// 		Header: map[string]string{},
// 	}
// }

// var conn net.Conn

type ConnectionResponse struct {
	conn       net.Conn
	headersMap map[string]string
}

func getHTTPResponse(httpCode int, message, contentType string) []byte {
	return []byte("HTTP/1.1 " + strconv.Itoa(httpCode) + " " + message + "\r\nContent-Type:" + contentType + "\r\nContent-Length: " + strconv.Itoa(len(message)) + "\r\nConnection: close\r\n\r\n" + message)
}

func (c *ConnectionResponse) Write(data []byte) (int, error) {
	return c.conn.Write(getHTTPResponse(200, string(data), c.headersMap["Content-Type"]))
}

func (c *ConnectionResponse) Header() HTTPHeader {
	return c.headersMap

}

func (c *ConnectionResponse) WriteHeader(statusCode int) {
	c.conn.Write(getHTTPResponse(statusCode, "", c.headersMap["Content-Type"]))
}

func handleTCPConnection(netConn net.Conn) {
	defer netConn.Close()
	reader := make([]byte, 4096)

	n, err := netConn.Read(reader)
	netConn.SetReadDeadline(time.Now().Add(10 * time.Second))
	if err != nil {
		fmt.Println("Read Error ", err.Error())
		return
	}

	httpContext := string(reader[:n])
	//
	lines := strings.Split(httpContext, "\n")
	fmt.Println(lines[0])
	startLineComponents := strings.Split(lines[0], " ")
	path := startLineComponents[1]
	httpVersion := startLineComponents[2]
	body := strings.Join(lines[len(lines)-1:], "\n")
	if !strings.Contains(httpVersion, "HTTP/1.1") {
		netConn.Write(InternalServerError("Unsupported HTTP Version"))
		return
	}
	httpHandler.RLock()
	fmt.Println(httpHandler.handlers)
	httpHandler.RUnlock()
	appropriateHandler, exists := httpHandler.handlers[path]
	if exists {
		w := &ConnectionResponse{conn: netConn, headersMap: map[string]string{
			"Content-Type": "text/html",
		}}
		appropriateHandler(w, &BasicHTTPOptions{
			Method: startLineComponents[0],
			Path:   path,
			Body:   strings.NewReader(body),
			Header: map[string]string{},
		})
	} else {
		msg := NotFound("Page Not Found")
		fmt.Println(string(msg))
		_, err = netConn.Write(NotFound("Not Found"))
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
	}

	// fmt.Println(httpContext)
	// data := []byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: 12\r\nConnection: close\r\n\r\nHello world!")
	// _, err = netConn.Write(data)
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// 	return
	// }
	// path := "sample.mp4"
	// f, err := os.Open(path)
	// if err != nil {
	// 	return
	// }
	// defer f.Close()

	// info, err := f.Stat()
	// if err != nil || !info.Mode().IsRegular() {
	// 	return
	// }
	// size := info.Size()

	// // 3) Write a proper HTTP/1.1 response head (CRLF line endings!)
	// header := fmt.Sprintf(
	// 	"HTTP/1.1 200 OK\r\n"+
	// 		"Content-Type: %s\r\n"+
	// 		"Content-Length: %d\r\n"+
	// 		"Connection: close\r\n"+
	// 		"\r\n",
	// 	"video/mp4; charset=utf-8", size,
	// )
	// if _, err := io.WriteString(netConn, header); err != nil {
	// 	return
	// }

	// // 4) Stream the file (no buffering in memory)
	// if _, err := io.Copy(netConn, f); err != nil {
	// 	// client may have gone away; usually safe to ignore
	// 	return
	// }
}

func Handle(path string, handler HandlerFunc) {
	httpHandler.Lock()
	defer httpHandler.Unlock()
	httpHandler.handlers[path] = handler
	fmt.Println("Added handler for ", path)
}

func ListenAndServe(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	for {
		localConn, err := ln.Accept()
		if err != nil {
			fmt.Println("Error accepting: ", err)
		}
		// conn = localConn
		go handleTCPConnection(localConn)
	}
}
