package main

import (
	"GO02_02/GO02_02lib"
	"fmt"
	"net/http"
)

var A01 = 3

func handle(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "A01 = %d\n", A01)
	fmt.Fprintf(w, "A02 = %t\n", A02)
	fmt.Fprintf(w, "A03 = %s\n", GO02_02lib.A03)
}

func main() {
	http.HandleFunc("/", handle)
	http.ListenAndServe(":4000", nil)
}
