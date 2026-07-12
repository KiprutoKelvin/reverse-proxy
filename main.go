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
	//	Do stuff
	defer conn.Close()

	reader := bufio.NewReader(conn)

	// parse request line
	requestLine, err := reader.ReadString('\n')
	if err != nil {
		// handle the error
		return nil
	}

	requestLine = strings.TrimRight(requestLine, "\r\n")
	parts := strings.SplitN(requestLine, " ", 3)
	if len(parts) != 3 {
		// request line malformed
		return nil
	}

	req := Request{
		method:  parts[0],
		path:    parts[1],
		version: parts[2],
	}

	// http headers
	headers := make(map[string][]string)

	for {
		headerLine, err := reader.ReadString('\n')
		if err != nil {
			return nil
		}

		headerLine = strings.TrimRight(headerLine, "\r\n")

		if headerLine == "" {
			// gotten to the end of the headers
			break
		}

		// key : value
		colonIndex := strings.Index(headerLine, ":")
		headerKey := strings.TrimSpace(headerLine[:colonIndex])
		headerValue := textproto.CanonicalMIMEHeaderKey(headerKey)

		headers[headerKey] = append(headers[headerKey], headerValue)

	}

	req.headers = headers

	// parse the incoming body associated with the request
	if cl, ok := req.headers["Content-Length"]; ok {
		// cl is a slice of strings, we need to convert it to an int
		contentLength, err := strconv.Atoi(cl[0])
		if err != nil {
			// something
		}

		if contentLength > 0 {
			bodyBytes := make([]byte, contentLength)

			_, err := reader.Read(bodyBytes)

			if err != nil {
				log.Fatal("...Went Wrong")
				return nil
			}

			req.body = bodyBytes
		}
	}

	log.Println(req)

	// sample response to client
	responseBytes := []byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n\r\nHello, World!\n")
	conn.Write(responseBytes)

	return &req
}
