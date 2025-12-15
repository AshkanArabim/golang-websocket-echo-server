package main

import (
	"net/http"
  "fmt"
)

func main() {
  http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
    fmt.Println("got a request")
    fmt.Fprint(w, "got u fam")
  })

  port := ":8000"
  fmt.Printf("serving on port %s\n", port)
  
  err := http.ListenAndServe(port, nil)
  if err != nil {
    panic(err)
  }
}
