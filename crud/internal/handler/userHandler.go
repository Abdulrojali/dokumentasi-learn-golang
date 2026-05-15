package userHandler

import (
	"encoding/json"
	"net/http"
)

// struct kosong
type dataBody struct {
	username, password string
}

func HandlerUser(m http.ResponseWriter, a *http.Request) {

	if a.Method == "POST" {
		// struct
		var req dataBody
		// ubah byte dari body dan di masukan ke variabel req
		err := json.NewDecoder(a.Body).Decode(&req)
		if err != nil {
			http.Error(m, "invalid push data body", http.StatusBadRequest)
		}
		// settings header
		m.Header().Set("content-type", "application/json")

		// menulis header status
		m.WriteHeader(http.StatusOK)

		// mengirim data ke client
		json.NewEncoder(m).Encode(req)
	}
}
