package main

import (
	"fmt"
	"sync"
	"time"
)

type customWaitGroup struct {
	counter   int
	semaphore chan struct{}
	mutex     sync.Mutex
}

func main() {
	wg := NewCustomWaitGroup()

	wg.Add(3)

	for i := 1; i <= 3; i++ {
		go func(id int) {
			defer wg.Done()

			fmt.Println("Горутина", id, "начала работу")

			time.Sleep(time.Second)

			fmt.Println("Горутина", id, "завершилась")
		}(i)
	}
	wg.Wait()
	fmt.Println("Все горутины завершились!")
}

func NewCustomWaitGroup() *customWaitGroup {
	return &customWaitGroup{
		counter:   0,
		semaphore: make(chan struct{}),
	}
}

func (wg *customWaitGroup) Add(delta int) {
	wg.mutex.Lock()
	defer wg.mutex.Unlock()

	wg.counter += delta
}
func (wg *customWaitGroup) Done() {
	wg.mutex.Lock()
	wg.counter--
	counter := wg.counter
	wg.mutex.Unlock()

	if counter == 0 {
		wg.semaphore <- struct{}{}
	}
}

func (wg *customWaitGroup) Wait() {
	wg.mutex.Lock()
	counter := wg.counter
	wg.mutex.Unlock()

	if counter == 0 {
		return
	}

	<-wg.semaphore
}
