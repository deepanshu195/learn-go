package main

import (
	"fmt"
	"sync"
	"time"
)

var (
	m     sync.RWMutex
	value int
)

func read(id int) {
	m.RLock()
	fmt.Printf("Reader %d reads value: %d\n", id, value)
	m.RUnlock()
}

func write(id int) {
	m.Lock()
	fmt.Printf("Writer %d updating value\n", id)
	value = id
	m.Unlock()
}

func main() {
	go read(1)
	go read(2)
	go write(1)
	go read(3)
	time.Sleep(time.Second)
}
