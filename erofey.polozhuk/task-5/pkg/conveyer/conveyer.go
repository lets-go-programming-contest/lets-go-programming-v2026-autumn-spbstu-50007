package conveyer
import ("sync"
		"context"
		
)
type Conveyer struct{
	Size int
	Chans map[string]chan string
	Mut sync.RWMutex
	Handlers []func(ctx context.Context) error
}

func (c *Conveyer) HaveChan(name string) chan string{
	for i,v := range c.Chans{
		if name == <-v{
			return c.Chans[i]
		} 
	}
	return make(chan string)
}

func New(size int) *Conveyer{
	return &Conveyer{Size: size}
}


func (c *Conveyer) RegisterDataModificato(fn func(ctx context.Context, input chan string, output chan string),
	error,
    input string,
    output string,
)


func (c *Conveyer) RegisterSeparator(fn func(ctx context.Context, input chan string, outputs []chan string) error,
    input string,
    outputs []string,
)

func (c *Conveyer) RegisterMultiplexor(fn func(ctx context.Context, inputs []chan string, output chan string) error,
    inputs []string,
    output string,
)

func (c *Conveyer) Send(input string, data string) error
func (c *Conveyer) Recv(output string) (string, error)








