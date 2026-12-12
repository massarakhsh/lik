package custom

import (
	"sync"
	"time"
)

type Custom struct {
	gate     sync.RWMutex
	nextAt   time.Time
	isActive bool
}

func (custom *Custom) IsActive() bool {
	custom.gate.RLock()
	defer custom.gate.RUnlock()

	return custom.isActive
}

func (custom *Custom) SetNeed() {
	custom.SetDuration(0)
}

func (custom *Custom) SetDuration(duration time.Duration) {
	custom.gate.Lock()
	defer custom.gate.Unlock()

	custom.nextAt = time.Now().Add(duration)
}

func (custom *Custom) OnIf() bool {
	custom.gate.Lock()
	defer custom.gate.Unlock()

	if custom.isActive || time.Since(custom.nextAt) < 0 {
		return false
	}

	custom.isActive = true
	return true
}

func (custom *Custom) OffDuration(duration time.Duration) {
	custom.gate.Lock()
	defer custom.gate.Unlock()

	custom.isActive = false
	custom.nextAt = time.Now().Add(duration)
}
