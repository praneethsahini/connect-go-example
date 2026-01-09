package main

import (
  "context"
  "log"
  "net/http"

  greetv1 "connect/gen/greet/v1"
  "connect/gen/greet/v1/greetv1connect"

  "connectrpc.com/connect"
)

func main() {
  client := greetv1connect.NewGreetServiceClient(
    http.DefaultClient,
    "http://localhost:8080",
    // TO TOGGLE BETWEEN GRPC AND CONNECT API
    connect.WithGRPC(),
  )
  res, err := client.Greet(
    context.Background(),
    &greetv1.GreetRequest{Name: "Praneeth"},
  )
  if err != nil {
    log.Println(err)
    return
  }
  log.Println(res.Greeting)
}