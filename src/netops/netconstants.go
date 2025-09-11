package netops

import "fmt"

const headerEnd string = "\r\n"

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

func (req *Request) toString() string {
	return fmt.Sprintf("%s %s %s %s %v", req.Method.toString(), req.Path, req.Version, string(req.Body), req.QueryParams)
}

// MARK: - HTTP Method enum and related functions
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
