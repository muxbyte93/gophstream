package kafka

import (
	"context"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type Log interface {
	Info(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
}

type KafkaProducerImpl struct {
	writer *kafka.Writer
	log    Log
}

func NewKafkaProducer(ctx context.Context, brokers []string, topic string, log Log) *KafkaProducerImpl {
	kp := &KafkaProducerImpl{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Balancer: &kafka.LeastBytes{},
		},
		log: log,
	}

	kp.log.Info("Kafka producer created", zap.String("topic", topic), zap.Strings("brokers", brokers))
	return kp
}

func (kp *KafkaProducerImpl) SendMessage(ctx context.Context, topic string, message []byte) error {
	kp.log.Info("Sending message", zap.String("topic", topic), zap.Int("bytes", len(message)))

	err := kp.writer.WriteMessages(ctx,
		kafka.Message{
			Topic: topic,
			Value: message,
		},
	)

	if err != nil {
		kp.log.Error("Failed to send message", zap.Error(err), zap.String("topic", topic), zap.Int("bytes", len(message)))
		return err
	}

	kp.log.Info("Message sent successfully", zap.String("topic", topic), zap.Int("bytes", len(message)))
	return nil
}
