# go-event-emitter

Local Pub-Sub implementation for Go language. Inspired by Node.js EventEmitter.

## Installation

```bash
go get github.com/coffeesipee/go-event-emitter
```

## Usage

```go
	e := New(1) // worker count 1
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

	fmt.Println("num", num) // 2

    e.Off("test")
```

### Functions

- `New(workerCount int) EventEmitter`

    Create a new instance of event emitter.

- `On(event string, handler EventHandler)`

    Register an event handler.

- `Off(event string)`

    Unregister an event handler.

- `Emit(event string, args ...any)`

    Emit an event.

- `Shutdown()`

    Shutdown the event emitter.

### Types

- `EventEmitter`
- `EventHandler`
- `Handler`
- `Job`
