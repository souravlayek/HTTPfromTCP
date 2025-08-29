package http

import "strconv"

const (
	HTTP400 = 400
	HTTP401 = 401
	HTTP403 = 403
	HTTP404 = 404
	HTTP500 = 500
)

func getHTTPError(httpCode int, message string) []byte {
	return []byte("HTTP/1.1 " + strconv.Itoa(httpCode) + " " + message + "\r\nContent-Type: text/plain\r\nContent-Length: " + strconv.Itoa(len(message)) + "\r\nConnection: close\r\n\r\n" + message)
}

func BadRequest(message string) []byte {
	return getHTTPError(HTTP400, message)
}

func Unauthorized(message string) []byte {
	return getHTTPError(HTTP401, message)
}

func Forbidden(message string) []byte {
	return getHTTPError(HTTP403, message)
}

func NotFound(message string) []byte {
	return getHTTPError(HTTP404, message)
}

func InternalServerError(message string) []byte {
	return getHTTPError(HTTP500, message)
}
