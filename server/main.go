package main

import (
	"net/http"
  "fmt"
)

func main() {
  srvaddr := ":8080"

  s := &http.Server{
    Addr: srvaddr,
    Handler: &echoServer{},
  }

  fmt.Printf("Listening on %s\n", srvaddr)
  err := s.ListenAndServe()
  if err != nil {
    fmt.Println(err.Error())
  }
}
