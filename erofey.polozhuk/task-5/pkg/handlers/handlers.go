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
func DataModificator(ctx context.Context, input chan string, output chan string) error{
	for {
		select{
		case <-ctx.Done():
			return nil
		case text, ok := <-input:
			if !ok{
				return nil
			}
			if strings.Contains(text, "no decorator"){
				return errors.New("can't be decorated")
			}
			if !strings.HasPrefix(text, "decorated: "){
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

func Separetor(ctx context.Context, input chan string, outputs []chan string) error{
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

func Multiplexor(ctx context.Context, inputs []chan string, output chan string) error{
	var wGroup sync.WaitGroup
	wGroup.Add(len(inputs))
	dow:= func(index int){
		defer wGroup.Done()
		if strings.Contains(<-inputs[index], "no multiplexer") {
			wGroup.Done()
		}	
		output <- <-inputs[index]
	}
	for i := range inputs{
		wGroup.Wait()
		go dow(i)
	}
	return nil
}