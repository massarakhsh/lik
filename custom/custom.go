package custom

import (
	"sync"
	"time"
)

type Custom struct {
	gate     sync.RWMutex
	lastAt   time.Time
	isActive bool
}

func (c *Custom) IsActive() bool {
	c.gate.RLock()
	defer c.gate.RUnlock()

	return c.isActive
}

func (c *Custom) OnDuration(duration time.Duration) bool {
	c.gate.Lock()
	defer c.gate.Unlock()

	if c.isActive || time.Since(c.lastAt) < duration {
		return false
	}

	c.isActive = true
	c.lastAt = time.Now()
	return true
}

func (c *Custom) Off() {
	c.gate.Lock()
	defer c.gate.Unlock()

	c.isActive = false
	c.lastAt = time.Now()
}
