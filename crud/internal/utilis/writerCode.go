package utilisWriterCode

import (
	"net/http"
)

func writerCodeUtilis(response http.ResponseWriter, status int, data any) {
	response.Header().set("content-type", "application-json")
}
