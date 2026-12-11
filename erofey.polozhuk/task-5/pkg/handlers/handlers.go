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
func PrefDecorate(ctx context.Context, input chan string, output chan string) error{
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
				text = text + "decorated: " 
			}
			select {
				case <-ctx.Done():
					return nil
				case output <- text:
        	}
		}
	}
}

func Separate(ctx context.Context, input chan string, outputs []chan string) error{
	for {
		select
		if len(outputs)==0{
		return errors.New(unf)
		}
		var counter int
		for  str := range input{
			outputs[counter%len(outputs)] <- str
			counter++ 
		}
		return nil
	}
	
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error{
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