package main

import (
	"fmt"
	"net"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment this block to pass the first stage

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221.")
		os.Exit(1)
	}

	fmt.Println("Binded to port 4221")

	// From here and on, the request is processed
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		fmt.Println("Connection Accepted!")

		go handleRequest(conn)
	}
}

func handleRequest(conn net.Conn) {
	buf := make([]byte, 1024)

	// this reads any data comming from the connection into the buf variable
	reqContentLength, err := conn.Read(buf)
	if err != nil {
		fmt.Println("Error reading buffer", err)
		os.Exit(1)
	}

	req := string(buf[:reqContentLength])

	fmt.Println(req)

	stringFields := strings.Fields(req)

	fmt.Printf("Fields are: %q", stringFields)

	pathParam := stringFields[1]

	returnContent := ""

	if len(pathParam) > 1 {
		switch {
		case strings.HasPrefix(pathParam, "/echo/"):
			stringContent := pathParam[6:]
			returnContent = fmt.Sprintf("Content-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(stringContent), stringContent)
		case strings.HasPrefix(pathParam, "/user-agent"):
			userAgentContent := stringFields[6]
			returnContent = fmt.Sprintf("Content-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(userAgentContent), userAgentContent)
		default:
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		}
	}

	conn.Write([]byte("HTTP/1.1 200 OK\r\n" + returnContent + "\r\n"))
}
