package engine

import (
	"fmt"
	"sync/atomic"
)

type Submission struct {
	UserID  string `json:"user_id"`
	Correct bool   `json:"correct"`
}

type GameEngine struct {
	Input     chan Submission
	winnerSet int32
	winnerID  atomic.Value
	correct   int64
	incorrect int64
}

func NewEngine() *GameEngine {
	return &GameEngine{
		Input: make(chan Submission, 2000),
	}
}

func (g *GameEngine) Start() {

	go func() {
		for s := range g.Input {
			go g.process(s)
		}
	}()
}

func (g *GameEngine) process(s Submission) {

	if !s.Correct {
		atomic.AddInt64(&g.incorrect, 1)
		return
	}

	atomic.AddInt64(&g.correct, 1)

	if atomic.CompareAndSwapInt32(&g.winnerSet, 0, 1) {
		g.winnerID.Store(s.UserID)
		fmt.Println("Winner:", s.UserID)
	}
}

func (g *GameEngine) Winner() (string, bool) {
	if atomic.LoadInt32(&g.winnerSet) == 1 {
		v := g.winnerID.Load()
		if v != nil {
			return v.(string), true
		}
	}
	return "", false
}

func (g *GameEngine) Stats() (int64, int64) {
	return atomic.LoadInt64(&g.correct), atomic.LoadInt64(&g.incorrect)
}
