package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/pouya350/task-5/pkg/conveyer"
	"github.com/pouya350/task-5/pkg/handlers"
)

func main() {
	c := conveyer.New(10)

	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "factory_in", "marked")
	c.RegisterSeparator(handlers.SeparatorFunc, "marked", []string{"worker_1", "worker_2"})
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"worker_1", "worker_2"}, "factory_out")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- c.Run(ctx)
	}()

	items := []string{
		"worker 1: detail A",
		"worker 2: detail B",
		"worker 3: defect no multiplexer",
		"decorated: worker 4: detail C",
	}

	for _, item := range items {
		if err := c.Send("factory_in", item); err != nil {
			log.Fatalf("send error: %v", err)
		}
	}

	for {
		val, err := c.Recv("factory_out")
		if err != nil {
			log.Fatalf("recv error: %v", err)
		}
		if val == conveyer.Undefined {
			fmt.Println("shift ended")
			break
		}
		fmt.Println("ready:", val)
	}

	if err := <-done; err != nil {
		log.Printf("conveyer error: %v", err)
	} else {
		fmt.Println("factory stopped")
	}
}
