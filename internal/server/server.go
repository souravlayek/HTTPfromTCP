package server

import (
	"bytes"
	"io"
	"log"
	"net"
	"strconv"
	"sync/atomic"

	"github.com/souravlayek/httpfromtcp/internal/request"
	"github.com/souravlayek/httpfromtcp/internal/response"
)

type Server struct {
	listener net.Listener
	isClosed atomic.Bool
	handler  Handler
}

type Handler func(io.Writer, *request.Request) *HandlerError

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

func (h *HandlerError) Error(w io.Writer) {
	response.WriteStatusLine(w, h.StatusCode)
	response.WriteHeaders(w, response.GetDefaultHeaders(len(h.Message)))
	w.Write([]byte(h.Message))
}
func Serve(port int, handler Handler) (*Server, error) {
	ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, err
	}
	server := &Server{
		listener: ln,
		handler:  handler,
	}
	go server.listen()

	return server, nil
}

func (s *Server) Close() error {
	s.isClosed.Store(true)
	return s.listener.Close()
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.isClosed.Load() {
				return
			}
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close() // Connection will be closed even if the below code throw error
	request, err := request.RequestFromReader(conn)
	if err != nil {
		hErr := &HandlerError{
			StatusCode: response.HTTP400,
			Message:    err.Error(),
		}
		hErr.Error(conn)
		return
	}
	buf := bytes.NewBuffer([]byte{})
	handlerErr := s.handler(buf, request)
	if handlerErr != nil {
		handlerErr.Error(conn)
		return
	}
	b := buf.Bytes()
	response.WriteStatusLine(conn, response.HTTP200)
	headers := response.GetDefaultHeaders(len(b))
	response.WriteHeaders(conn, headers)
	conn.Write(b)
}
