package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {

	remoteUdpAddr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		panic(err)
	}

	udpConn, err := net.DialUDP("udp", nil, remoteUdpAddr)
	if err != nil {
		panic(err)
	}
	defer udpConn.Close()

	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Printf("> ")

		input, err := reader.ReadString('\n')
		if err != nil {
			panic(err)
		}

		udpConn.Write([]byte(input))

	}

}
