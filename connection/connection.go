package connection

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"

	"github.com/codecrafters-io/http-server-starter-go/handlers"
	"github.com/codecrafters-io/http-server-starter-go/router"
)

func HandleConnections(l net.Listener) {
	r := router.Constructor()
	r.Register("GET", "/", handlers.HandleGet)
	r.Register("GET", "/echo", handlers.HandleGetEcho)
	r.Register("GET", "/user-agent", handlers.HandleGetUserAgent)
	r.Register("GET", "/files", handlers.HandleGetFile)
	r.Register("POST", "/files", handlers.HandlePostFile)

	for {
		conn, err := l.Accept()
		if err != nil {
			slog.Error("Error accepting connection: ", "error", err)
			os.Exit(1)
		}

		fmt.Println("Connection Accepted!")

		go handleRequest(r, conn)
	}
}

func handleRequest(r router.Router, conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)

	for {
		// this reads any data comming from the connection into the buf variable
		reqContentLength, err := conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				slog.Info("Client closed the connection")
				return
			}
			slog.Error("Error reading buffer", "error", err)
			os.Exit(1)
		}

		rawReq := string(buf[:reqContentLength])

		slog.Info("New Request: ", "info", rawReq)

		request := handlers.NewRequest(rawReq)
		response := handlers.Response(conn)

		key := [2]string{request.Method, ("/" + request.BasePath)}

		targetHandler, ok := r[key]
		if !ok {
			response.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
			return
		}

		targetHandler(request, response)

		shouldCloseConnection := len(request.ConnectionClose) > 0
		if shouldCloseConnection {
			return
		}
	}
}
