package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func main() {
	for {

		listener, err := net.Listen("tcp", ":42069")
		handleError(err)
		conn, err := listener.Accept()
		handleError(err)
		log.Println("Connection has been accepted")

		lines := getLinesChannel(conn)
		for line := range lines {
			fmt.Printf("%s\n", line)

		}
		listener.Close()

	}
}

func getLinesChannel(c net.Conn) <-chan string {
	out := make(chan string, 1)

	var currentLine string
	go func() {
		defer c.Close()
		defer close(out)

		for {
			data := make([]byte, 8)
			count, err := c.Read(data)

			if err == io.EOF {
				out <- currentLine + string(data[:count])
				break
			}
			handleError(err)

			readBytes := data[:count]
			parts := strings.Split(string(readBytes), "\n")

			if len(parts) == 1 {
				currentLine += parts[0]
				continue
			}

			if len(parts) == 2 {
				line := currentLine + parts[0]
				currentLine = parts[1]
				out <- line
			}

		}
	}()

	return out
}

func handleError(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
