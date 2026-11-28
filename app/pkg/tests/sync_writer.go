package tests

import (
	"io"
	"sync"
)

// syncWriter lets the program's goroutines write to one buffer a test then reads.
type syncWriter struct {
	lock sync.Mutex
	w    io.Writer
}

// Write writes the line while no other goroutine does.
func (s *syncWriter) Write(line []byte) (int, error) {
	s.lock.Lock()
	defer s.lock.Unlock()
	return s.w.Write(line)
}
