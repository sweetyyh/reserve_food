package main

import (
  "fmt"
  "yierbubu_project/store"
)

func main() {
  if err := store.Init(); err != nil {
    panic(err)
  }
  fmt.Println("sqlite initialized")
}
