package internal

import (
	"fmt"
	"math/rand"
	"net/http"
)

func StartMockServer() {
	http.HandleFunc("/unstable", func(w http.ResponseWriter, r *http.Request) {
		if rand.Intn(100) < 60 { // 60% error chance
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintln(w, "Something went wrong!")
			return
		}
		fmt.Fprintln(w, "Hello from mock server!")
	})
	fmt.Println("Mock server running on :8081")
	http.ListenAndServe(":8081", nil)
}
