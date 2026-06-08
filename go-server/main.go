package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fileserver := http.FileServer(http.Dir("./static"))

	http.Handle("/", fileserver)

	http.HandleFunc("/hello", helloHandler)

	http.HandleFunc("/form", formHandler)

	fmt.Printf("Starting server on port 8080\n")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}

}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/hello" {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintf(w, "Hello, World!")
}

func formHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil{
		fmt.Fprintf(w,"Parseform error:%v", err)
	}
	fmt.Fprintf (w, "POST request successful\n")
	fmt.Fprintf (w, "Name = %s\n", r.FormValue("name"))
	fmt.Fprintf (w, "Address = %s\n", r.FormValue("address"))


	http.ServeFile(w, r, "./static/form.html")
}