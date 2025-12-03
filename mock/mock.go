package mock

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
	"time"

	"game-engine/engine"
)

func RunUsers(n int) {
	var wg sync.WaitGroup
	wg.Add(n)

	for i := 1; i <= n; i++ {
		go func(id int) {
			defer wg.Done()

			delay := rand.Intn(990) + 10
			time.Sleep(time.Duration(delay) * time.Millisecond)

			sub := engine.Submission{
				UserID:  "user-" + strconv.Itoa(id),
				Correct: rand.Intn(100) < 20,
			}

			body, _ := json.Marshal(sub)
			http.Post("http://localhost:8080/submit",
				"application/json", bytes.NewReader(body))

		}(i)
	}

	wg.Wait()
}
