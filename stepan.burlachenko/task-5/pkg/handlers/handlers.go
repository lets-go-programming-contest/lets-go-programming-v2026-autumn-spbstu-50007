package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	const prefix = "decorated: "
	for {
		select {
		case <-ctx.Done():
			return nil
		case v, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(v, "no decorator") {
				return errors.New("can't be decorated")
			}

			if !strings.HasPrefix(v, prefix) {
				v = prefix + v
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- v:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	i := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case v, ok := <-input:
			if !ok {
				return nil
			}

			out := outputs[i%len(outputs)]
			i++

			select {
			case <-ctx.Done():
				return nil
			case out <- v:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var wg sync.WaitGroup
	merged := make(chan string)

	for _, in := range inputs {
		wg.Add(1)
		go func(in chan string) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case v, ok := <-in:
					if !ok {
						return
					}

					select {
					case <-ctx.Done():
						return
					case merged <- v:
					}
				}
			}
		}(in)
	}

	go func() { wg.Wait(); close(merged) }()

	for {
		select {
		case <-ctx.Done():
			return nil
		case v, ok := <-merged:
			if !ok {
				return nil
			}

			if strings.Contains(v, "no multiplexer") {
				continue
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- v:
			}
		}
	}
}
