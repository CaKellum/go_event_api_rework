package netops

import "fmt"

type RequestHandler func(Request) Response

var getEndpointMap map[string]RequestHandler = make(map[string]RequestHandler)
var headEndpointMap map[string]RequestHandler = make(map[string]RequestHandler)
var postEndpointMap map[string]RequestHandler = make(map[string]RequestHandler)
var putEndpointMap map[string]RequestHandler = make(map[string]RequestHandler)
var deleteEndpointMap map[string]RequestHandler = make(map[string]RequestHandler)
var connectEndpointMap map[string]RequestHandler = make(map[string]RequestHandler)
var optionsEndpointMap map[string]RequestHandler = make(map[string]RequestHandler)
var traceEndpointMap map[string]RequestHandler = make(map[string]RequestHandler)
var patchEndpointMap map[string]RequestHandler = make(map[string]RequestHandler)

type endpointError struct {
	endpoint string
	method   MethodHTTP
}

func (e *endpointError) Error() string {
	return fmt.Sprintf("%s already exists for %s method", e.endpoint, e.method.toString())
}

func RegisterEndpoint(method MethodHTTP, endpoint string, handler RequestHandler) error {
	switch method {
	case GET:
		if getEndpointMap[endpoint] != nil {
			return &endpointError{endpoint: endpoint, method: method}
		}
		getEndpointMap[endpoint] = handler
	case HEAD:
		if headEndpointMap[endpoint] != nil {
			return &endpointError{endpoint: endpoint, method: method}
		}
		headEndpointMap[endpoint] = handler
	case POST:
		if postEndpointMap[endpoint] != nil {
			return &endpointError{endpoint: endpoint, method: method}
		}
		postEndpointMap[endpoint] = handler
	case PUT:
		if putEndpointMap[endpoint] != nil {
			return &endpointError{endpoint: endpoint, method: method}
		}
		putEndpointMap[endpoint] = handler
	case DELETE:
		if deleteEndpointMap[endpoint] != nil {
			return &endpointError{endpoint: endpoint, method: method}
		}
		deleteEndpointMap[endpoint] = handler
	case CONNECT:
		if connectEndpointMap[endpoint] != nil {
			return &endpointError{endpoint: endpoint, method: method}
		}
		connectEndpointMap[endpoint] = handler
	case OPTIONS:
		if optionsEndpointMap[endpoint] != nil {
			return &endpointError{endpoint: endpoint, method: method}
		}
		optionsEndpointMap[endpoint] = handler
	case TRACE:
		if traceEndpointMap[endpoint] != nil {
			return &endpointError{endpoint: endpoint, method: method}
		}
		traceEndpointMap[endpoint] = handler
	case PATCH:
		if patchEndpointMap[endpoint] != nil {
			return &endpointError{endpoint: endpoint, method: method}
		}
		patchEndpointMap[endpoint] = handler
	}
	return nil
}

func getHandlerFor(method MethodHTTP, endpoint string) RequestHandler {
	switch method {
	case GET:
		return getEndpointMap[endpoint]
	case HEAD:
		return headEndpointMap[endpoint]
	case POST:
		return postEndpointMap[endpoint]
	case PUT:
		return putEndpointMap[endpoint]
	case DELETE:
		return deleteEndpointMap[endpoint]
	case CONNECT:
		return connectEndpointMap[endpoint]
	case OPTIONS:
		return optionsEndpointMap[endpoint]
	case TRACE:
		return traceEndpointMap[endpoint]
	case PATCH:
		return patchEndpointMap[endpoint]
	}
	return nil
}
