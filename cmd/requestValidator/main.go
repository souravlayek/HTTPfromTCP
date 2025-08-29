package main

import (
	"fmt"
	"strings"

	"github.com/souravlayek/httpfromtcp/internal/request"
)

func main() {
	fmt.Println(request.RequestFromReader(strings.NewReader("POST /coffee HTTP/1.1\r\nHost: localhost:8080\r\nUser-Agent: curl/8.7.1\r\nAccept: */*\r\nContent-Type: application/json\r\nContent-Length: 22\r\n\r\n{\"flavor\":\"dark mode\"}\r\n")))

}
