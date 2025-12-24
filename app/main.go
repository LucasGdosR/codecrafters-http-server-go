package main

import (
	"fmt"
	"net"
	"os"
	"strings"
)

const OK = "HTTP/1.1 200 OK"
const BAD_REQUEST = "HTTP/1.1 400 Bad Request"
const NOT_FOUND = "HTTP/1.1 404 Not Found"

func main() {
	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go func() {
			buffer := make([]byte, 4096)
			conn.Read(buffer)
			req := string(buffer)
			components := strings.Split(req, "\r\n")

			request_line, request_headers, request_body := components[0], components[1:len(components)-1], components[len(components)-1]
			_, _ = request_headers, request_body
			request_line_fields := strings.Split(request_line, " ")
			path := request_line_fields[1]

			response_status_line, response_headers, response_body := OK, "\r\n", "\r\n"

			switch {
			case path == "/":
			case len(path) >= len("/echo/") && path[:len("/echo/")] == "/echo/":
				response_headers += fmt.Sprintf(
					"Content-Type: text/plain\r\nContent-Length: %v\r\n",
					len(path)-len("/echo/"),
				)
				response_body += path[len("/echo/"):]
			case path == "/user-agent":
				response_status_line = BAD_REQUEST
				for _, h := range request_headers {
					components := strings.Split(h, ": ")
					if strings.ToLower(components[0]) == "user-agent" {
						response_status_line = OK
						response_headers += fmt.Sprintf(
							"Content-Type: text/plain\r\nContent-Length: %v\r\n",
							len(components[1]),
						)
						response_body += components[1][:len(components[1])]
						break
					}
				}
			default:
				response_status_line = NOT_FOUND
			}
			conn.Write([]byte(response_status_line + response_headers + response_body))
		}()
	}
}
