package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type echoServer struct {} // implements the Handler interface

func (e *echoServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
  // accept websocket connection
  c, err := websocket.Accept(w, r, nil)

  // handle any errors
  if err != nil {
    fmt.Println(err.Error())
    return
  }
  defer c.CloseNow()

  // start the r/w loop
  for {
    // read
    ctx := context.Background()
    var v any
    err := wsjson.Read(ctx, c, &v)

    if websocket.CloseStatus(err) == websocket.StatusNormalClosure {
      break
    }
    if err != nil {
      fmt.Println(err.Error())
      return
    }

    // print
    fmt.Println("received data:")
    fmt.Println(v)

    // write
    err = wsjson.Write(ctx, c, &v)
    if err != nil {
      fmt.Println(err.Error())
      return
    }
  }
}
