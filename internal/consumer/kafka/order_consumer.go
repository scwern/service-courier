package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/IBM/sarama"

	"service-courier/internal/event"
	"service-courier/internal/service"
)

const retryBackoff = 2 * time.Second

type OrderEventHandler interface {
	Handle(ctx context.Context, orderEvent event.OrderEvent) error
}

type OrderConsumer struct {
	consumerGroup sarama.ConsumerGroup
	dlqProducer   sarama.SyncProducer

	topic    string
	dlqTopic string
	handler  OrderEventHandler
}

func NewOrderConsumer(
	brokers []string,
	topic string,
	dlqTopic string,
	groupID string,
	handler OrderEventHandler,
) (*OrderConsumer, error) {
	config := sarama.NewConfig()
	config.Version = sarama.V2_8_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	consumerGroup, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, err
	}

	producerConfig := sarama.NewConfig()
	producerConfig.Version = sarama.V2_8_0_0
	producerConfig.Producer.Return.Successes = true

	dlqProducer, err := sarama.NewSyncProducer(brokers, producerConfig)
	if err != nil {
		_ = consumerGroup.Close()
		return nil, err
	}

	return &OrderConsumer{
		consumerGroup: consumerGroup,
		dlqProducer:   dlqProducer,
		topic:         topic,
		dlqTopic:      dlqTopic,
		handler:       handler,
	}, nil
}

func (c *OrderConsumer) Run(ctx context.Context) {
	for {
		if err := c.consumerGroup.Consume(ctx, []string{c.topic}, c); err != nil {
			log.Printf("order consumer error: %v", err)
		}

		if ctx.Err() != nil {
			return
		}
	}
}

func (c *OrderConsumer) Close() error {
	if err := c.consumerGroup.Close(); err != nil {
		_ = c.dlqProducer.Close()
		return err
	}
	return c.dlqProducer.Close()
}

func (c *OrderConsumer) Setup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (c *OrderConsumer) Cleanup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (c *OrderConsumer) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for {
		select {
		case message, ok := <-claim.Messages():
			if !ok {
				return nil
			}

			var orderEvent event.OrderEvent
			if err := json.Unmarshal(message.Value, &orderEvent); err != nil {
				log.Printf("unmarshal order event error: %v", err)

				if dlqErr := c.sendToDLQ(message, err); dlqErr != nil {
					log.Printf("send order event to dlq error: %v", dlqErr)
					continue
				}

				session.MarkMessage(message, "")
				continue
			}

			if err := c.handler.Handle(session.Context(), orderEvent); err != nil {
				log.Printf("handle order event error: %v", err)

				if errors.Is(err, service.ErrUnsupportedOrderStatus) {
					if dlqErr := c.sendToDLQ(message, err); dlqErr != nil {
						log.Printf("send order event to dlq error: %v", dlqErr)
						continue
					}

					session.MarkMessage(message, "")
					continue
				}

				if errors.Is(err, service.ErrNoAvailableCouriers) {
					c.waitBeforeRetry(session.Context())
					return err
				}

				return err
			}

			session.MarkMessage(message, "")

		case <-session.Context().Done():
			return nil
		}
	}
}

func (c *OrderConsumer) waitBeforeRetry(ctx context.Context) {
	timer := time.NewTimer(retryBackoff)
	defer timer.Stop()

	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}

func (c *OrderConsumer) sendToDLQ(message *sarama.ConsumerMessage, cause error) error {
	headers := []sarama.RecordHeader{
		{
			Key:   []byte("x-original-topic"),
			Value: []byte(message.Topic),
		},
		{
			Key:   []byte("x-error"),
			Value: []byte(cause.Error()),
		},
	}

	dlqMessage := &sarama.ProducerMessage{
		Topic:   c.dlqTopic,
		Key:     sarama.ByteEncoder(message.Key),
		Value:   sarama.ByteEncoder(message.Value),
		Headers: headers,
	}

	_, _, err := c.dlqProducer.SendMessage(dlqMessage)
	return err
}
