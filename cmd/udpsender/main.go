package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	ln, err := net.ResolveUDPAddr("udp", ":8080")
	if err != nil {
		fmt.Println(err)
	}
	conn, err := net.DialUDP("udp", nil, ln)
	if err != nil {
		fmt.Println(err)
	}
	defer conn.Close()
	// Create a new bufio.Reader that reads from os.Stdin
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		str, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println(err)
		}
		if _, err = conn.Write([]byte(str)); err != nil {
			fmt.Println(err)
		}
	}
}
