package main

import (
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/souravlayek/httpfromtcp/internal/request"
	"github.com/souravlayek/httpfromtcp/internal/response"
	"github.com/souravlayek/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w io.Writer, r *request.Request) *server.HandlerError {
		switch r.RequestLine.RequestTarget {
		case "/yourproblem":
			return &server.HandlerError{
				StatusCode: response.HTTP400,
				Message:    "Your problem is not my problem\n",
			}
		case "/myproblem":
			return &server.HandlerError{
				StatusCode: response.HTTP500,
				Message:    "Woopsie, my bad \n",
			}
		default:
			response.WriteStatusLine(w, response.HTTP200)
			response.WriteHeaders(w, response.GetDefaultHeaders(len("All good, frfr\n")))
			w.Write([]byte("All good, frfr\n"))
			return nil
		}
	})
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
