package jobs

import "sync"

var Store = struct {
	sync.RWMutex
	Data map[string]*Job
}{
	Data: make(map[string]*Job),
}
