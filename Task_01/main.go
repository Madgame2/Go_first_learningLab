package main

import (
	"GO02_01/go02_01lib"
	"fmt"
	"net/http"
)

const C01 = 3.14

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "C01 = %f\n", C01)
	fmt.Fprintf(w, "C02 = %e\n", C02)
	fmt.Fprintf(w, "C03 = %f\n", go02_01lib.C03)
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":3000", nil)
}
