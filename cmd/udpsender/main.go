package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	udpAddress, err := net.ResolveUDPAddr("udp", "127.0.0.1:42069")
	handleError(err)
	conn, err := net.DialUDP("udp", nil, udpAddress)
	handleError(err)

	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(">")
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Print(err)
		}
		_, err = conn.Write([]byte(line))
		if err != nil {
			log.Print(err)
		}
	}

}

func handleError(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
