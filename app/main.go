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
	defer conn.Close()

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

	fmt.Printf("Request fields are: %q\n\n", stringFields)

	pathParam := stringFields[1]

	if len(pathParam) > 1 {
		switch {
		case strings.HasPrefix(pathParam, "/echo/"):
			handleGetEcho(conn, pathParam)
		case strings.HasPrefix(pathParam, "/files/"):
			handleGetFile(conn, pathParam)
		case pathParam == "/user-agent":
			handleGetUserAgent(conn, stringFields)
		default:
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))

		}
	} else {
		conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
	}
}

func handleGetEcho(conn net.Conn, pathParam string) {
	stringContent := pathParam[6:]
	responseContent := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s\r\n", len(stringContent), stringContent)
	conn.Write([]byte(responseContent))
}

func handleGetUserAgent(conn net.Conn, stringFields []string) {
	userAgentContent := stringFields[6]
	responseContent := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s\r\n", len(userAgentContent), userAgentContent)
	conn.Write([]byte(responseContent))
}

func handleGetFile(conn net.Conn, pathParam string) {
	filename := pathParam[7:]
	fileDirectory := os.Args[2]
	filePath := fileDirectory + filename

	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Error reading file: ", err)
		conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		return
	}

	fileContent := string(data)
	contentLength := len(data)
	responseContent := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n%s\r\n", contentLength, fileContent)
	conn.Write([]byte(responseContent))
}
