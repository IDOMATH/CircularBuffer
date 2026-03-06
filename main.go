package main

import (
	"errors"
	"fmt"
	"sync"
)

type CircularBuffer[T comparable] struct {
	Buffer       []T
	PushIndex    int
	ConsumeIndex int
	ZeroValue    T
}

func NewCircuilarBuffer[T comparable](size int, zeroValue T) *CircularBuffer[T] {
	buf := make([]T, size)
	for i := range buf {
		buf[i] = zeroValue
	}

	return &CircularBuffer[T]{Buffer: buf, PushIndex: 0, ConsumeIndex: 0, ZeroValue: zeroValue}
}

func (cb *CircularBuffer[T]) Push(val T) error {
	if cb.Buffer[cb.PushIndex] != cb.ZeroValue {
		return errors.New("error buffer full")
	}
	cb.Buffer[cb.PushIndex] = val
	cb.PushIndex = (cb.PushIndex + 1) % len(cb.Buffer)

	return nil
}

func (cb *CircularBuffer[T]) Consume() (T, error) {
	if cb.Buffer[cb.ConsumeIndex] == cb.ZeroValue {
		return cb.ZeroValue, errors.New("error buffer empty")
	}
	val := cb.Buffer[cb.ConsumeIndex]
	cb.Buffer[cb.ConsumeIndex] = cb.ZeroValue
	cb.ConsumeIndex = (cb.ConsumeIndex + 1) % len(cb.Buffer)

	return val, nil
}

func main() {
	buffer := NewCircuilarBuffer[int](8, -1)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		for i := 0; i < 100; i++ {
			err := buffer.Push(i)
			if err != nil {
				fmt.Println(err)
			}
		}
		wg.Done()
	}()

	go func() {
		for i := 0; i < 100; i++ {
			val, err := buffer.Consume()
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Consumed: ", val)
			}
		}
		wg.Done()
	}()

	wg.Wait()
}
