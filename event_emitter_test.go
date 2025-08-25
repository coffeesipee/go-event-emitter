package event_emitter_test

import (
	"fmt"
	"testing"
	"time"

	event_emitter "github.com/coffeesipee/go_event_emitter"
)

func TestNew(t *testing.T) {
	e := event_emitter.New(1)
	defer e.Shutdown()

	if e == nil {
		t.Fatal("expected non nil")
	}
}

func TestOn(t *testing.T) {
	e := event_emitter.New(1)
	defer e.Shutdown()

	num := 1
	e.On("test", func(args ...any) {
		val := args[0].(int)
		num += val
	})

	e.Emit("test", 1)

	time.Sleep(1 * time.Second)
	if num != 2 {
		t.Fatal("expected num to be 2")
	}

	fmt.Println("num", num)
}

func TestOff(t *testing.T) {
	e := event_emitter.New(1)
	defer e.Shutdown()

	num := 1
	e.On("test", func(args ...any) {
		val := args[0].(int)
		num += val
	})

	e.Off("test")

	e.Emit("test", 1)

	time.Sleep(1 * time.Second)
	if num != 1 {
		t.Fatal("expected num to be 1")
	}

	fmt.Println("num", num)
}

func TestEmit(t *testing.T) {
	e := event_emitter.New(1)
	defer e.Shutdown()

	num := 1
	e.On("test", func(args ...any) {
		val := args[0].(int)
		num += val
	})

	e.Emit("test", 1)

	time.Sleep(1 * time.Second)
	if num != 2 {
		t.Fatal("expected num to be 2")
	}

	fmt.Println("num", num)
}
