package rabbit

import (
	"context"
	"errors"
	"log"
	"time"

	"vyshmarket/internal/events"
)

type Handler interface {
	Handle(context.Context, []byte) error
}

func Listen(ctx context.Context, address, queue string, handler Handler) {
	for ctx.Err() == nil {
		if err := consume(ctx, address, queue, handler); err != nil {
			log.Printf("очередь %s, повтор через секунду: %v", queue, err)
		}
		time.Sleep(time.Second)
	}
}

func consume(ctx context.Context, address, queue string, handler Handler) error {
	conn, err := connect(address, queue)
	if err != nil {
		return err
	}
	defer conn.client.Close()
	if err = conn.channel.Qos(16, 0, false); err != nil {
		return err
	}
	messages, err := conn.channel.ConsumeWithContext(ctx, queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	for message := range messages {
		err = handler.Handle(ctx, message.Body)
		if errors.Is(err, events.ErrInvalid) {
			if err = message.Reject(false); err != nil {
				return err
			}
			continue
		}
		//при ошибке базы закрываем соединение без подтверждения
		if err != nil {
			return err
		}
		if err = message.Ack(false); err != nil {
			return err
		}
	}
	return nil
}
