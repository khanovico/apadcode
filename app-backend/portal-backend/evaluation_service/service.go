package evaluationservice

import (
	"context"
	"errors"
	"sync"

	"github.com/apadlab/portal-backend/evaluation_service/consumers"
	"github.com/apadlab/portal-backend/pkg/rmq"
)

type Service struct {
	consumers []consumers.Consumer
}

func NewService(consumerList ...consumers.Consumer) *Service {
	return &Service{consumers: consumerList}
}

func (s *Service) Run(ctx context.Context) error {
	if len(s.consumers) == 0 {
		return errors.New("evaluation service has no consumers configured")
	}

	for _, consumer := range s.consumers {
		if err := consumer.EnsureQueue(); err != nil {
			return err
		}
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(s.consumers))
	var wg sync.WaitGroup

	for _, consumer := range s.consumers {
		consumer := consumer
		wg.Add(1)
		go func() {
			defer wg.Done()
			opts := rmq.ConsumeOptions{
				Queue:    consumer.Queue(),
				Consumer: consumer.Name(),
				AutoAck:  false,
			}
			if err := rmq.Consume(runCtx, opts, consumer.Handle); err != nil && !errors.Is(err, context.Canceled) {
				errCh <- err
				cancel()
			}
		}()
	}

	go func() {
		wg.Wait()
		close(errCh)
	}()

	for err := range errCh {
		if err != nil {
			return err
		}
	}

	return runCtx.Err()
}
