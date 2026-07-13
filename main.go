package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Wiki is the core entity (build variant 2).
type Wiki struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Status string `json:"status"`
}

var items = []Wiki{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting wiki service, pw=" + dbPassword)
	http.HandleFunc("/wikis", listHandler)
	http.ListenAndServe(":8082", nil) // error ignored (smell)
}
