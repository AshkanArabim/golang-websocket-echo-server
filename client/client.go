package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
  resp, err := http.Get("http://localhost:8000/test")
  if err != nil {
    panic(err)
  }
  defer resp.Body.Close()

  // print the response
  fmt.Println(io.ReadAll(resp.Body))
}
