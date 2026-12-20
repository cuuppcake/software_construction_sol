package rabbit

import (
	"context"
	"errors"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	address  string
	queue    string
	conn     *connection
	returned chan amqp.Return
}

func NewPublisher(address, queue string) *Publisher {
	return &Publisher{address: address, queue: queue}
}

func (p *Publisher) open() error {
	conn, err := connect(p.address, p.queue)
	if err != nil {
		return err
	}
	if err = conn.channel.Confirm(false); err != nil {
		conn.client.Close()
		return err
	}
	p.conn = conn
	p.returned = conn.channel.NotifyReturn(make(chan amqp.Return, 1))
	return nil
}

func (p *Publisher) Publish(ctx context.Context, id string, body []byte) error {
	if p.conn == nil {
		if err := p.open(); err != nil {
			return err
		}
	}
	err := p.send(ctx, id, body)
	if err != nil {
		p.conn.client.CloseDeadline(time.Now().Add(time.Second))
		p.conn = nil
	}
	return err
}

func (p *Publisher) send(ctx context.Context, id string, body []byte) error {
	confirmation, err := p.conn.channel.PublishWithDeferredConfirm("", p.queue, true, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Persistent, MessageId: id, Body: body,
	})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ok, err := confirmation.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("брокер не подтвердил публикацию")
	}
	//возврат сообщения без маршрута приходит до подтверждения
	select {
	case <-p.returned:
		return errors.New("сообщение не попало в очередь")
	default:
		return nil
	}
}
