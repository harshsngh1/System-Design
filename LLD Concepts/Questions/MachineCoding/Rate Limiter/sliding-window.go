package rate_limiter

import (
	"fmt"
	"sync"
	"time"
)

type RateLimiter struct {
	mu       sync.Mutex
	limit    int
	interval time.Duration
	request  map[string][]time.Time
}

func NewRateLimiter(limit int, interval time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:    limit,
		interval: interval,
		request:  make(map[string][]time.Time),
	}
}

func (r *RateLimiter) AllowRequest(userId string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	windowStart := now.Add(-r.interval)

	// Remove outdated requests
	request := r.request[userId]
	for len(request) > 0 && request[0].Before(windowStart) {
		request = request[1:]
	}

	// Allow request if within limit
	if len(request) < r.limit {
		r.request[userId] = append(request, now)
		return true
	}

	// Update requests
	r.request[userId] = request
	return false
}

func main() {
	limiter := NewRateLimiter(3, time.Second*10)

	userID := "user1"
	for i := 0; i < 5; i++ {
		allowed := limiter.AllowRequest(userID)
		if allowed {
			fmt.Println("Request allowed")
		} else {
			fmt.Println("Request denied")
		}
		time.Sleep(time.Second * 3)
	}
}
