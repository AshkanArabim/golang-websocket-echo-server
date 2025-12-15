package main

import (
	"context"
	"fmt"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func main() {
  ctx := context.Background()

  // connect to server
  c, _, err := websocket.Dial(ctx, "ws://localhost:8080", nil)
  if err != nil {
    fmt.Println(err.Error())
  }
  defer c.CloseNow()

  // send random shit
  wsjson.Write(ctx, c, "hello from websocket!")
  var v any
  wsjson.Read(ctx, c, &v)
  fmt.Println(v)
  
  // gracefully close connection
  c.Close(websocket.StatusNormalClosure, "")
}
