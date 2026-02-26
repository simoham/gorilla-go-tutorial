package main

import (
    "net/http"
    "github.com/gorilla/mux"
    "flag"
    "log"
    "time"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Welcome Home Page\n"))
}

func ServiceHandler(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Welcome Services Page\n"))
}

func ProductHandler(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Welcome Products Page\n"))
}

func ContactHandler(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Welcome Contact Page\n"))
}


func main(){
    var dir string

    flag.StringVar(&dir, "dir", ".", "the directory to serve files from. Defaults to the current dir")
    flag.Parse()

    r := mux.NewRouter()

    r.HandleFunc("/", HomeHandler)
    r.HandleFunc("/services", ServiceHandler)
    r.HandleFunc("/products", ProductHandler)
    r.HandleFunc("/contact", ContactHandler)

    http.Handle("/", r)

     r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir(dir))))

    srv := &http.Server{
        Handler:      r,
        Addr:         "127.0.0.1:8000",
        // Good practice: enforce timeouts for servers you create!
        WriteTimeout: 15 * time.Second,
        ReadTimeout:  15 * time.Second,
    }
    log.Fatal(srv.ListenAndServe())
}
