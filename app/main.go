package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

const OK = "HTTP/1.1 200 OK"
const CREATED = "HTTP/1.1 201 Created"
const BAD_REQUEST = "HTTP/1.1 400 Bad Request"
const NOT_FOUND = "HTTP/1.1 404 Not Found"

func main() {
	directory := flag.String("directory", "", "Directory where files are stored")
	flag.Parse()
	_ = *directory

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
			for n, err := conn.Read(buffer); n != 0 && err == nil; n, err = conn.Read(buffer) {
				req := string(buffer)
				components := strings.Split(req, "\r\n")

				request_line, request_headers, request_body := components[0], components[1:len(components)-1], components[len(components)-1]
				_ = request_body
				request_line_fields := strings.Split(request_line, " ")
				path := request_line_fields[1]

				response_status_line, response_headers, response_body := OK, "\r\n", "\r\n"

				switch {
				case path == "/":
				case strings.HasPrefix(path, "/echo/"):
					response_headers += fmt.Sprintf(
						"Content-Type: text/plain\r\nContent-Length: %v\r\n",
						len(path)-len("/echo/"),
					)
					response_body += path[len("/echo/"):]
				case path == "/user-agent":
					if val, ok := get_header("user-agent", request_headers); ok {
						response_headers += fmt.Sprintf(
							"Content-Type: text/plain\r\nContent-Length: %v\r\n",
							len(val),
						)
						response_body += val
					} else {
						response_status_line = BAD_REQUEST
					}
				case strings.HasPrefix(path, "/files/"):
					full_path := *directory + path[len("/files/"):]
					switch request_line_fields[0] {
					case "GET":
						if file, err := os.ReadFile(full_path); err == nil {
							response_headers += fmt.Sprintf(
								"Content-Type: application/octet-stream\r\nContent-Length: %v\r\n",
								len(file),
							)
							response_body += string(file)
						} else {
							response_status_line = NOT_FOUND
						}
					case "POST":
						if val, ok := get_header("content-length", request_headers); ok {
							if n, err := strconv.ParseUint(val, 10, 64); err == nil && os.WriteFile(full_path, []byte(request_body[:n]), 0o644) == nil {
								response_status_line = CREATED
							} else {
								response_status_line = BAD_REQUEST
							}
						} else {
							response_status_line = BAD_REQUEST
						}
					default:
						response_status_line = NOT_FOUND
					}
				default:
					response_status_line = NOT_FOUND
				}
				if val, ok := get_header("connection", request_headers); ok && val == "close" {
					conn.Write([]byte(response_status_line + response_headers + "Connection: close\r\n" + response_body))
					conn.Close()
					break
				}
				conn.Write([]byte(response_status_line + response_headers + response_body))
			}
		}()
	}
}

func get_header(key string, headers []string) (val string, ok bool) {
	for _, h := range headers {
		components := strings.Split(h, ": ")
		if strings.ToLower(components[0]) == key {
			val, ok = components[1], true
			return
		}
	}
	return
}
