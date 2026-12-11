package conveyer

import (
	"context"
	"errors"
	"sync"
)

var ErrChanNotFound = errors.New("chan not found")

const Undefined = "undefined"

type handlerFunc func(ctx context.Context) error

type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []handlerFunc
	stop     chan struct{}
	stopped  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	if ch, ok := c.channels[name]; ok {
		return ch
	}

	ch := make(chan string, c.size)
	c.channels[name] = ch

	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input, output string) {

	c.mu.Lock()
	defer c.mu.Unlock()

	in, out := c.getOrCreate(input), c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ins := make([]chan string, len(inputs))
	for i, name := range inputs {
		ins[i] = c.getOrCreate(name)
	}

	out := c.getOrCreate(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	in := c.getOrCreate(input)
	outs := make([]chan string, len(outputs))

	for i, name := range outputs {
		outs[i] = c.getOrCreate(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

func (c *Conveyer) Send(name string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.stopped {
		return errors.New("conveyer stopped")
	}

	ch, ok := c.channels[name]
	if !ok {
		return ErrChanNotFound
	}

	select {
	case ch <- data:
		return nil
	case <-c.stop:
		return errors.New("conveyer stopped")
	}
}

func (c *Conveyer) Recv(name string) (string, error) {
	c.mu.RLock()
	ch, ok := c.channels[name]
	c.mu.RUnlock()
	if !ok {
		return "", ErrChanNotFound
	}

	v, ok := <-ch
	if !ok {
		return Undefined, nil
	}
	return v, nil
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.Lock()
	if c.stop == nil {
		c.stop = make(chan struct{})
	}
	handlers := c.handlers
	c.mu.Unlock()

	var wg sync.WaitGroup

	errCh := make(chan error, len(handlers))

	for _, h := range handlers {
		wg.Add(1)
		go func(h handlerFunc) {
			defer wg.Done()
			if err := h(ctx); err != nil {
				errCh <- err
			}
		}(h)
	}

	allDone := make(chan struct{})
	go func() { wg.Wait(); close(allDone) }()

	var runErr error
	select {
	case <-ctx.Done():
		runErr = ctx.Err()
	case err := <-errCh:
		runErr = err
	case <-allDone:
		runErr = nil
	}

	cancel()
	<-allDone

	close(c.stop)
	c.mu.Lock()
	c.stopped = true
	for _, ch := range c.channels {
		close(ch)
	}
	c.mu.Unlock()

	return runErr
}
