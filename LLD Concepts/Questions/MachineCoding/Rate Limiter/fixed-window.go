package rate_limiter

import (
	"fmt"
	"sync"
	"time"
)

type FixedRateLimiter struct {
	mu       sync.Mutex
	interval time.Duration
	limit    int
	request  map[string]int
	lastTime map[string]time.Time
}

func NewFixedRateLimiter(limit int, interval time.Duration) *FixedRateLimiter {
	return &FixedRateLimiter{
		limit:    limit,
		interval: interval,
		request:  make(map[string]int),
		lastTime: make(map[string]time.Time),
	}
}

func (f *FixedRateLimiter) AllowRequest(userId string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	windowStart := now.Truncate(f.interval)

	// Check if we are in a new window interval
	if last, exist := f.lastTime[userId]; !exist || last.Before(windowStart) {
		f.lastTime[userId] = windowStart
		f.request[userId] = 0
	}

	// Allow request if within limit
	if f.request[userId] < f.limit {
		f.request[userId]++
		return true
	}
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
