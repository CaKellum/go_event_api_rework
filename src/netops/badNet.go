package netops

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
)

const headerEnd string = "\r\n"

func WriteStatusLine(code int, message string) string {
	return fmt.Sprintf("HTTP/1.1 %d %s", code, message)
}

func WriteHeaders(conn net.Conn, statusLine string, headers map[string]string) {
	statusLineWriteable := fmt.Sprintf("%s %s", statusLine, headerEnd)
	fmt.Fprint(conn, statusLineWriteable)
	for key, value := range headers {
		line := fmt.Sprintf("%s: %s %s", key, value, headerEnd)
		fmt.Fprint(conn, line)
	}
	fmt.Fprint(conn, headerEnd)
}

type MethodHTTP int64

const (
	GET MethodHTTP = iota
	HEAD
	POST
	PUT
	DELETE
	CONNECT
	OPTIONS
	TRACE
	PATCH
)

func StrToMethodHTTP(s string) MethodHTTP {
	var method MethodHTTP
	switch s {
	case "GET":
		method = GET
	case "HEAD":
		method = HEAD
	case "POST":
		method = POST
	case "PUT":
		method = PUT
	case "DELETE":
		method = DELETE
	case "CONNECT":
		method = CONNECT
	case "OPTIONS":
		method = OPTIONS
	case "TRACE":
		method = TRACE
	case "PATCH":
		method = PATCH
	}
	return method
}

func (m MethodHTTP) toString() string {
	var method string
	switch m {
	case GET:
		method = "GET"
	case HEAD:
		method = "HEAD"
	case POST:
		method = "POST"
	case PUT:
		method = "PUT"
	case DELETE:
		method = "DELETE"
	case CONNECT:
		method = "CONNECT"
	case OPTIONS:
		method = "OPTIONS"
	case TRACE:
		method = "TRACE"
	case PATCH:
		method = "PATCH"
	}
	return method
}

type Request struct {
	Method      MethodHTTP
	Path        string
	QueryParams map[string]string
	Version     string
	Headers     map[string]string
	Body        []byte
}

type Response struct {
	Body     []byte
	HttpCode int
	Msg      string
}

func (res Response) toString() string {
	return fmt.Sprintf("%s %d %s", string(res.Body), res.HttpCode, res.Msg)
}

type RequestHandler func(Request) Response

func (req *Request) toString() string {
	return fmt.Sprintf("%s %s %s %s %v", req.Method.toString(), req.Path, req.Version, string(req.Body), req.QueryParams)
}

func ReadConnection(conn net.Conn) (Request, error) {
	buf := make([]byte, 2048)
	if _, err := conn.Read(buf); err != nil {
		return Request{}, err
	}
	strreq := string(buf)
	headerBits := strings.Split(strreq, "\r\n\r\n")
	reqParts := strings.Split(headerBits[0], headerEnd)
	headerMap := make(map[string]string)
	for _, part := range reqParts[1:] {
		parts := strings.Split(part, ":")
		if len(parts) != 2 {
			continue
		}
		headerMap[parts[0]] = parts[1]
	}
	reqMainInfo := strings.Split(reqParts[0], " ")
	pathParts := strings.Split(reqMainInfo[1], "?")
	queryParamMap := make(map[string]string)
	for param := range strings.SplitSeq(pathParts[1], "&") {
		paramParts := strings.Split(param, "=")
		if len(paramParts) != 2 {
			continue
		}
		queryParamMap[paramParts[0]] = paramParts[1]
	}
	req := Request{
		Method:      StrToMethodHTTP(reqMainInfo[0]),
		Path:        pathParts[0],
		QueryParams: queryParamMap,
		Version:     reqMainInfo[2],
		Headers:     headerMap,
	}
	bodysection := []byte(headerBits[1])
	size := strings.TrimSpace(req.Headers["Content-Length"])
	size_int := len(bodysection) - 1
	if size != "" {
		var err error
		size_int, err = strconv.Atoi(size)
		if err != nil {
			fmt.Printf("failed to convert %s to int", size)
			conn.Close()
			return Request{}, err
		}
	}
	req.Body = bodysection[:size_int]
	return req, nil
}

func handleconnection(handler RequestHandler, conn net.Conn) {
	defer conn.Close()

	req, err := ReadConnection(conn)
	if err != nil {
		fmt.Println("error reading the request")
		return
	}
	fmt.Println(req.toString())

	// get body []byte and response code & msg
	response := handler(req)
	headers := map[string]string{
		"Content-Length": fmt.Sprintf("%d", len(response.Body)),
		"Content-Type":   "application/json",
	}
	WriteHeaders(conn, WriteStatusLine(response.HttpCode, response.Msg), headers)
	fmt.Println(response.toString())
	conn.Write(response.Body)
}

func StartServer(handler RequestHandler) {
	lnc := net.ListenConfig{KeepAlive: 0}
	ln, err := lnc.Listen(context.TODO(), "tcp", ":8080")
	if err != nil {
		panic("Something is horribly wrong")
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			panic("didn't accept")
		}
		handleconnection(handler, conn)
	}
}
