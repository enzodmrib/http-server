package handlers

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"

	"github.com/codecrafters-io/http-server-starter-go/contenttype"
)

type Request struct {
	Method          string
	Path            string
	BasePath        string
	PathVariable    string
	HttpVersion     string
	Host            string
	UserAgent       string
	Accept          string
	ContentType     string
	ContentLength   string
	AcceptEncoding  string
	ConnectionClose string
	Body            string
}

func NewRequest(rawReq string) Request {
	var method, path, httpVersion, host, contentType, userAgent, accept, contentLength, acceptEncoding, connectionClose, body string

	requestFieldAssigners := map[string]func(val string){
		"Host":           func(val string) { host = val },
		"Content-Type":   func(val string) { contentType = val },
		"User-Agent":     func(val string) { userAgent = val },
		"Accept":         func(val string) { accept = val },
		"Content-Length": func(val string) { contentLength = val },
		"Accept-Encoding": func(val string) {
			if strings.Contains(val, "gzip") {
				acceptEncoding = "gzip"
			}
		},
		"Connection": func(val string) { connectionClose = val },
	}

	lines := strings.Split(rawReq, "\r\n")

	fields := strings.Split(lines[0], " ")
	method = fields[0]
	path = fields[1]
	httpVersion = fields[2]

	var bodyStartIndex int
	for i := 1; i < len(lines); i++ {
		if len(lines[i]) == 0 {
			bodyStartIndex = i + 1
			break
		}

		fields = strings.Split(lines[i], ": ")
		requestFieldAssigner := requestFieldAssigners[fields[0]]
		requestFieldAssigner(fields[1])
	}

	for i := bodyStartIndex; i < len(lines); i++ {
		body += lines[i]
	}

	pathParams := strings.Split(path, "/")

	request := Request{
		Method:          method,
		Path:            path,
		BasePath:        pathParams[1],
		HttpVersion:     httpVersion,
		Host:            host,
		UserAgent:       userAgent,
		Accept:          accept,
		ContentType:     contentType,
		ContentLength:   contentLength,
		AcceptEncoding:  acceptEncoding,
		ConnectionClose: connectionClose,
		Body:            body,
	}
	if len(pathParams) > 2 {
		request.PathVariable = pathParams[2]
	}

	return request
}

type Response net.Conn

func HandleGet(request Request, response Response) {
	response.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
}

func HandleGetEcho(request Request, response Response) {
	body := request.PathVariable

	var acceptEncodingHeader string
	if len(request.AcceptEncoding) > 0 {
		acceptEncodingHeader = "Content-Encoding: " + request.AcceptEncoding + "\r\n"

		var buf bytes.Buffer
		w := gzip.NewWriter(&buf)
		w.Write([]byte(body))
		w.Flush()
		w.Close()

		body = buf.String()
	}

	var closeConnectionHeader string
	if len(request.ConnectionClose) > 0 {
		closeConnectionHeader = "Connection: " + request.ConnectionClose + "\r\n"
	}
	responseContent := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n%s%sContent-Length: %d\r\n\r\n%s", acceptEncodingHeader, closeConnectionHeader, len(body), body)
	response.Write([]byte(responseContent))
}

func HandleGetUserAgent(request Request, response Response) {
	userAgentContent := request.UserAgent
	var closeConnectionHeader string
	if len(request.ConnectionClose) > 0 {
		closeConnectionHeader = "Connection: " + request.ConnectionClose + "\r\n"
	}
	responseContent := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n%sContent-Length: %d\r\n\r\n%s", closeConnectionHeader, len(userAgentContent), userAgentContent)
	response.Write([]byte(responseContent))
}

func HandleGetFile(request Request, response Response) {
	filename := request.PathVariable
	fileDirectory := os.Args[2]
	if len(os.Args) < 2 {
		slog.Error("--directory flag not provided")
		response.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		return
	}
	filePath := fileDirectory + filename

	data, err := os.ReadFile(filePath)
	if err != nil {
		slog.Error("Error reading file", "error", err)
		response.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		return
	}

	var closeConnectionHeader string
	if len(request.ConnectionClose) > 0 {
		closeConnectionHeader = "Connection: " + request.ConnectionClose + "\r\n"
	}
	fileContent := string(data)
	contentLength := len(data)
	responseContent := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\n%sContent-Length: %d\r\n\r\n%s", closeConnectionHeader, contentLength, fileContent)
	response.Write([]byte(responseContent))
}

func HandlePostFile(request Request, response Response) {
	if request.ContentType != string(contenttype.APPLICATION_OCTET_STREAM) {
		slog.Error("incorrect content type")
		response.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		return
	}

	filename := request.PathVariable
	if len(os.Args) < 2 {
		slog.Error("--directory flag not provided")
		response.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		return
	}
	fileDirectory := os.Args[2]
	filePath := fileDirectory + filename

	f, err := os.Create(filePath)
	if err != nil {
		slog.Error("Error creating file: ", "error", err)
		response.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
		return
	}

	defer f.Close()

	_, err = f.Write([]byte(request.Body))
	if err != nil {
		slog.Error("Error writing to file: ", "error", err)
		response.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
		return
	}

	responseContent := "HTTP/1.1 201 Created\r\n\r\n"
	response.Write([]byte(responseContent))
}
