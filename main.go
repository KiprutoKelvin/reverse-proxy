/**
create a server
listen for connections
parse connections
	- request line
	- headers
parse the network
return hardcoded response
**/

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"net/textproto"
	"strconv"
	"strings"
)

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("An Error Occured")
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}

		go handleConnection(conn)
	}
}

type Request struct {
	method  string
	path    string
	version string
	headers map[string][]string
	body    []byte
}

func handleConnection(conn net.Conn) *Request {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	// 1. Parse request line
	requestLine, err := reader.ReadString('\n')
	if err != nil {
		return nil
	}

	requestLine = strings.TrimRight(requestLine, "\r\n")
	parts := strings.SplitN(requestLine, " ", 3)
	if len(parts) != 3 {
		return nil
	}

	req := Request{
		method:  parts[0],
		path:    parts[1],
		version: parts[2],
	}

	// 2. Parse HTTP headers
	headers := make(map[string][]string)

	for {
		headerLine, err := reader.ReadString('\n')
		if err != nil {
			return nil
		}

		headerLine = strings.TrimRight(headerLine, "\r\n")
		if headerLine == "" {
			break
		}

		colonIndex := strings.Index(headerLine, ":")
		if colonIndex == -1 {
			continue // Skip malformed headers safely
		}

		headerKey := textproto.CanonicalMIMEHeaderKey(strings.TrimSpace(headerLine[:colonIndex]))
		headerValue := strings.TrimSpace(headerLine[colonIndex+1:])

		headers[headerKey] = append(headers[headerKey], headerValue)
	}

	req.headers = headers

	// 3. Parse the incoming body BEFORE sending it upstream
	if cl, ok := req.headers["Content-Length"]; ok && len(cl) > 0 {
		contentLength, err := strconv.Atoi(cl[0])
		if err != nil {
			log.Printf("Failed to parse Content-Length: %v", err)
			return &req
		}

		if contentLength > 0 {
			bodyBytes := make([]byte, contentLength)
			_, err := io.ReadFull(reader, bodyBytes)
			if err != nil {
				log.Printf("Error reading body: %v", err)
				return &req
			}

			req.body = bodyBytes
		}
	}

	log.Println(req)

	// 4. Connect to backend, serialize the entire request, and forward it
	upstream, err := net.Dial("tcp", "localhost:3001")
	if err != nil {
		conn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\nContent-Length: 11\r\n\r\nBad Gateway"))
		log.Printf("Failed to connect to backend: %v", err)
		return &req
	}
	defer upstream.Close()

	// Forward serialized request bytes
	upstream.Write(serialize(&req))

	// Pipe the backend response right back to the client
	io.Copy(conn, upstream)

	return &req
}

func serialize(req *Request) []byte {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "%s %s %s\r\n", req.method, req.path, req.version)
	for name, values := range req.headers {
		for _, value := range values {
			fmt.Fprintf(&buf, "%s: %s\r\n", name, value)
		}
	}
	buf.WriteString("\r\n")
	buf.Write(req.body)

	return buf.Bytes()
}
