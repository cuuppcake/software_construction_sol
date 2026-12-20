package rabbit

import amqp "github.com/rabbitmq/amqp091-go"

type connection struct {
	client  *amqp.Connection
	channel *amqp.Channel
}

func connect(address, queue string) (*connection, error) {
	client, err := amqp.Dial(address)
	if err != nil {
		return nil, err
	}
	ch, err := client.Channel()
	if err != nil {
		client.Close()
		return nil, err
	}
	if err = declare(ch, queue); err != nil {
		client.Close()
		return nil, err
	}
	return &connection{client: client, channel: ch}, nil
}

func declare(ch *amqp.Channel, queue string) error {
	failed := queue + ".failed"
	_, err := ch.QueueDeclare(failed, true, false, false, false, nil)
	if err != nil {
		return err
	}
	_, err = ch.QueueDeclare(queue, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": failed,
	})
	return err
}
