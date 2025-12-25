package main

import (
	"bytes"
	"compress/gzip"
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
				headers_map := build_headers_map(request_headers)
				request_line_fields := strings.Split(request_line, " ")
				path := request_line_fields[1]

				response_status_line, response_headers, response_body := OK, "\r\n", "\r\n"

				switch {
				case path == "/":
				case strings.HasPrefix(path, "/echo/"):
					compressed := false
					if val, ok := headers_map["accept-encoding"]; ok {
						for _, encoding := range strings.Split(val, ", ") {
							if encoding == "gzip" {
								var buf bytes.Buffer
								zw := gzip.NewWriter(&buf)
								// TODO: error handling
								_, _ = zw.Write([]byte(path[len("/echo/"):]))
								// TODO: error handling
								_ = zw.Close()
								compressed_string := buf.String()
								response_headers += fmt.Sprintf(
									"Content-Encoding: gzip\r\nContent-Type: text/plain\r\nContent-Length: %v\r\n",
									len(compressed_string),
								)
								response_body += compressed_string
								compressed = true
								break
							}
						}
					}
					if !compressed {
						response_headers += fmt.Sprintf(
							"Content-Type: text/plain\r\nContent-Length: %v\r\n",
							len(path)-len("/echo/"),
						)
						response_body += path[len("/echo/"):]
					}
				case path == "/user-agent":
					if val, ok := headers_map["user-agent"]; ok {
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
						if val, ok := headers_map["content-length"]; ok {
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
				if val := headers_map["connection"]; val == "close" {
					conn.Write([]byte(response_status_line + response_headers + "Connection: close\r\n" + response_body))
					conn.Close()
					break
				}
				conn.Write([]byte(response_status_line + response_headers + response_body))
			}
		}()
	}
}

func build_headers_map(headers []string) map[string]string {
	m := make(map[string]string, len(headers))
	for _, h := range headers {
		kv := strings.Split(h, ": ")
		if len(kv) == 2 {
			m[strings.ToLower(kv[0])] = kv[1]
		}
	}
	return m
}
