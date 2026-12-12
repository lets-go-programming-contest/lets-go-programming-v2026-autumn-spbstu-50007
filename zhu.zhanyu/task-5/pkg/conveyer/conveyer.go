package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	errNoSuchChan    = errors.New("chan not found")
	errConveyerDone  = errors.New("conveyer is stopped")
	errAlreadyStarts = errors.New("conveyer already run")
)

const undefined = "undefined"

type stage struct {
	name string
	run  func(context.Context) error
}

type Line struct {
	mu       sync.RWMutex
	capacity int
	channels map[string]chan string
	stages   []stage
	started  bool

	done      chan struct{}
	closeOnce sync.Once
}

func New(size int) *Line {
	return &Line{
		capacity: size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
	}
}

func (l *Line) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.started {
		return
	}

	in := l.channel(input)
	out := l.channel(output)

	l.stages = append(l.stages, stage{
		name: "decorator " + input + "->" + output,
		run: func(ctx context.Context) error {
			return handler(ctx, in, out)
		},
	})
}

func (l *Line) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.started {
		return
	}

	in := l.channel(input)
	out := l.namedChannels(outputs)

	l.stages = append(l.stages, stage{
		name: "separator " + input,
		run: func(ctx context.Context) error {
			return handler(ctx, in, out)
		},
	})
}

func (l *Line) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.started {
		return
	}

	in := l.namedChannels(inputs)
	out := l.channel(output)

	l.stages = append(l.stages, stage{
		name: "multiplexer ->" + output,
		run: func(ctx context.Context) error {
			return handler(ctx, in, out)
		},
	})
}

func (l *Line) channel(name string) chan string {
	pipe, ok := l.channels[name]
	if !ok {
		pipe = make(chan string, l.capacity)
		l.channels[name] = pipe
	}

	return pipe
}

func (l *Line) namedChannels(names []string) []chan string {
	pipes := make([]chan string, len(names))
	for i, name := range names {
		pipes[i] = l.channel(name)
	}

	return pipes
}

func (l *Line) Run(ctx context.Context) error {
	l.mu.Lock()
	if l.started {
		l.mu.Unlock()

		return errAlreadyStarts
	}

	l.started = true
	stages := make([]stage, len(l.stages))
	copy(stages, l.stages)
	l.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error, len(stages))

	var workers sync.WaitGroup
	for _, st := range stages {
		workers.Add(1)

		go func(st stage) {
			defer workers.Done()
			if err := st.run(ctx); err != nil {
				failures <- err
				cancel()
			}
		}(st)
	}

	var runErr error

	select {
	case <-ctx.Done():
	case runErr = <-failures:
		cancel()
	}

	workers.Wait()
	close(failures)

	l.closeOnce.Do(func() { close(l.done) })

	l.mu.Lock()
	for _, pipe := range l.channels {
		close(pipe)
	}
	l.mu.Unlock()

	if runErr != nil {
		return fmt.Errorf("stage: %w", runErr)
	}

	return nil
}

func (l *Line) Send(input, data string) error {
	l.mu.RLock()
	defer l.mu.RUnlock()

	pipe, ok := l.channels[input]
	if !ok {
		return fmt.Errorf("%w: %q", errNoSuchChan, input)
	}

	select {
	case <-l.done:
		return errConveyerDone
	default:
	}

	select {
	case pipe <- data:
		return nil
	case <-l.done:
		return errConveyerDone
	}
}

func (l *Line) Recv(output string) (string, error) {
	l.mu.RLock()
	pipe, ok := l.channels[output]
	l.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("%w: %q", errNoSuchChan, output)
	}

	value, open := <-pipe
	if !open {
		return undefined, nil
	}

	return value, nil
}
