package main

import (
	"fmt"
	"net"
)

const network = "tcp"
const port = ":8080"

func main() {
	listener, err := net.Listen(network, port)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()

		if err != nil {
			fmt.Println(err)
			continue
		}

		go func(conn net.Conn) {
			defer conn.Close()
			conn.Write([]byte("OK\n"))
		}(conn)
	}
}
