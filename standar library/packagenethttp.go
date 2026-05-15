package main

// package net http adalah package yang di gunakan untuk web server dan http client

// macam macam http yang sering di gunakan

// memanggil http
import (
	"net/http"
)

// 1. http.listenAndServe ->digunakan untuk menjalan server di golang
// contoh

// func main() {
// 	fmt.Println("berjalan di server 8080")
// 	log.Fatal(http.ListenAndServe(":8080", nil))
// }

// 2. http.handlerFunc -> digunakan untuk mendaftarkan handler ke url
// contoh
// func checking(m http.ResponseWriter, w *http.Request) {
// 	if w.Method == "GET" {
// 		fmt.Println("true")
// 	} else {
// 		fmt.Println("false")
// 	}
// }

// func main() {
// 	http.HandleFunc("/users", checking)
// 	fmt.Println("berjalan di server 8080")
// 	log.Fatal(http.ListenAndServe(":8080", nil))
// }

// 3. http.ResponseWriter -> digunakna untuk mengirim repsonse ke user
// contoh
// func sendMassage(m http.ResponseWriter, w *http.Request) {
// 	if w.Method == "GET" {
// 		m.Write([]byte("this get"))
//     atau bisa menggunakan fmt.Fprintln() -> digunakan untuk mengirimkan data langsung dalam bentuk btye ke client
// 	}
// }

// func main() {
// 	http.HandleFunc("/massage", sendMassage)
// 	fmt.Println("berjalan di server 8080")
// 	log.Fatal(http.ListenAndServe(":8080", nil))
// }

// 4. http.request -> adalah permintaan dari client
func auth(m http.ResponseWriter, w *http.Request) {
	// w disini adalah alias untuk http.request isinya beragam

	// w.Metode -> menampilkan request method yang di kirim user bisa berupa get/post/delete/put

	// w.URL.path -> menampilkan url path yang di panggil dari client

	// w.URL.Query().Get("id") -> mengambil request query parameters dari client

	// w.Header.Get("Authorization") -> mengambil data dari http headers
}

// 5. http.status -> adalah status code yang di tampilkan berdasarkan kondisi pada request api
// macam macam status code

// http.StatusOK        // 200
// http.StatusCreated   // 201
// http.StatusNoContent // 204

// http.StatusBadRequest          // 400
// http.StatusUnauthorized        // 401
// http.StatusForbidden           // 403
// http.StatusNotFound            // 404
// http.StatusMethodNotAllowed    // 405

// http.StatusInternalServerError // 500

// 6. http.error -> cara cepat kirim response ERROR ke client

// contoh
// http.Error(w, "pesan error", http.StatusBadRequest)
// Artinya:

// Body → "pesan error"

// Status → 400/ http.StatusBadRequest

// Header → text/plain; charset=utf-8 / w
