package main

import (
	"fmt"
	"math/rand"
	"time"

	"game-engine/api"
	"game-engine/engine"
	"game-engine/mock"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	eng := engine.NewEngine()
	eng.Start()

	srv := api.NewServer(eng)
	srv.Start()

	go mock.RunUsers(1000)

	for {
		if w, ok := eng.Winner(); ok {
			fmt.Println("Confirmed Winner:", w)
			c, ic := eng.Stats()
			fmt.Println("Correct:", c, "Incorrect:", ic)
			break
		}

	}
}
