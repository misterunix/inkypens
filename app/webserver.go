package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func webserver() {

	mux := http.NewServeMux()
	mux.HandleFunc("/css/", cssHandler)
	mux.HandleFunc("/pen/", penViewHandler)
	mux.HandleFunc("/ink/", inkViewHandler)

	fmt.Println("Starting web server on :8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println("Error starting web server:", err)
	}

}

func cssHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css")
	fmt.Fprint(w, w3css)
}

func penViewHandler(w http.ResponseWriter, r *http.Request) {
	//fmt.Fprintf(w, "Pen View Page - Under Construction")
	tmpl, err := template.New("name").Parse(penviewTemplate)
	if err != nil {
		http.Error(w, "Error parsing template", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "Error executing template", http.StatusInternalServerError)
		return
	}

}
func inkViewHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Ink View Page - Under Construction")
}
