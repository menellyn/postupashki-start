package main

import (
	"bufio"
	"fmt"
	"net"
)

const network = "tcp"
const address = "localhost:8080"

func main() {
	conn, err := net.Dial(network, address)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	from_server, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println(err)
	}

	if from_server == "OK\n" {
		fmt.Printf("Success! Message from server: %s", from_server)
	} else {
		fmt.Printf("Error! Message from server: %s is not OK", from_server)
	}

}
