package main

import (
	"net"

	"github.com/souravlayek/httpfromtcp/internal/request"
)

// func getLinesChannel(f io.ReadCloser, ch chan<- string) {
// 	str := ""
// 	for {
// 		chunks := make([]byte, 8)
// 		_, err := f.Read(chunks)
// 		if err == io.EOF {
// 			str += string(chunks)
// 			break
// 		}
// 		if err != nil {
// 			panic(err)
// 		}
// 		if strings.Contains(string(chunks), "\n") {
// 			parts := strings.Split(string(chunks), "\n")

// 			str += parts[0]
// 			ch <- str
// 			str = parts[1]
// 			continue
// 		}
// 		str += string(chunks)
// 	}
// 	ch <- str
// 	close(ch)
// }

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			panic(err)
		}
		request.RequestFromReader(conn)

		conn.Close()
	}

}
