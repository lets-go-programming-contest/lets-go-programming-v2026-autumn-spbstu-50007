package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	unf = "undefined"
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case text, ok := <-input:
			if !ok {
				return nil
			}
			if strings.Contains(text, "no decorator") {
				return errors.New("can't be decorated")
			}
			if !strings.HasPrefix(text, "decorated: ") {
				text = "decorated: " + text
			}
			select {
			case <-ctx.Done():
				return nil
			case output <- text:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var wGroup sync.WaitGroup

	for _, v := range inputs {
		wGroup.Add(1)
		go func(inpt chan string) {
			defer wGroup.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case text, ok := <-inpt:
					if !ok {
						return
					}
					if strings.Contains(text, "no multiplexer") {
						continue
					}
					select {
					case <-ctx.Done():
						return
					case output <- text:
					}
				}
			}
		}(v)
	}

	wGroup.Wait()
	return nil
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	counter := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case text, ok := <-input:
			if !ok {
				return nil
			}
			select {
			case <-ctx.Done():
				return nil
			case outputs[counter%len(outputs)] <- text:
				counter++
			}
		}
	}

}
