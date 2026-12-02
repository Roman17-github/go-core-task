package main

import (
	"testing"
	"time"
)

func TestMyWaitGroup(t *testing.T) {
	wg := NewCustomWaitGroup()

	wg.Add(3)

	for i := 0; i < 3; i++ {
		go func() {
			defer wg.Done()

			time.Sleep(100 * time.Millisecond)
		}()
	}

	wg.Wait()
}

func TestMyWaitGroupWithoutGoroutines(t *testing.T) {
	wg := NewCustomWaitGroup()

	wg.Wait()
}

func TestMyWaitGroupWaitsForGoroutines(t *testing.T) {
	wg := NewCustomWaitGroup()

	wg.Add(1)

	done := make(chan struct{})

	go func() {
		defer wg.Done()

		time.Sleep(100 * time.Millisecond)

		close(done)
	}()

	wg.Wait()

	select {
	case <-done:
	default:
		t.Fatal("Wait() завершился раньше горутины")
	}
}

func TestMyWaitGroupMultipleGoroutines(t *testing.T) {
	wg := NewCustomWaitGroup()

	const goroutinesCount = 5

	wg.Add(goroutinesCount)

	for i := 0; i < goroutinesCount; i++ {
		go func() {
			defer wg.Done()
		}()
	}

	wg.Wait()
}
