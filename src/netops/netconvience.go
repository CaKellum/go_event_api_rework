package netops

func SuccessNoBody() Response {
	return Success(make([]byte, 0))
}

func Success(data []byte) Response {
	return Response{Body: data, HttpCode: 200, Msg: "ok"}
}

func MethodNotAllowedError() Response {
	return Response{Body: make([]byte, 0), HttpCode: 405, Msg: "Method Not Allowed"}
}

func InternalError() Response {
	return Response{Body: make([]byte, 0), HttpCode: 500, Msg: "Internal server error"}
}
