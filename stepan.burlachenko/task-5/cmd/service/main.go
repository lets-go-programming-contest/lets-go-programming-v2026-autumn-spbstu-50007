package main

import (
	"context"
	"fmt"
	"time"

	"github.com/stepches/task-4/pkg/conveyer"
	"github.com/stepches/task-4/pkg/handlers"
)

func main() {
	c := conveyer.New(0)
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	go func() {
		c.Send("in", "hello")
		c.Send("in", "no decorator boom")
	}()

	go func() {
		for {
			v, err := c.Recv("out")
			fmt.Println("recv:", v, err)
			if v == conveyer.Undefined {
				return
			}
		}
	}()

	fmt.Println("run finished:", c.Run(ctx))
}
