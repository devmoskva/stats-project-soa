package consumer

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/example/stats-project/stats-service/internal/models"
	"github.com/example/stats-project/stats-service/internal/repository"
)


type Config struct {
	Brokers       []string
	Topics        []string 
	GroupID       string
	BatchSize     int
	BatchInterval time.Duration
}


func (c Config) withDefaults() Config {
	if c.BatchSize <= 0 {
		c.BatchSize = 500
	}
	if c.BatchInterval <= 0 {
		c.BatchInterval = 5 * time.Second
	}
	if c.GroupID == "" {
		c.GroupID = "stats-service"
	}
	return c
}



type Consumer struct {
	cfg    Config
	repo   repository.Repository
	reader *kafka.Reader
	logger *log.Logger
}


func New(cfg Config, repo repository.Repository, logger *log.Logger) (*Consumer, error) {
	cfg = cfg.withDefaults()
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("kafka brokers are required")
	}
	if len(cfg.Topics) == 0 {
		return nil, errors.New("at least one topic is required")
	}
	if logger == nil {
		logger = log.Default()
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        cfg.GroupID,
		GroupTopics:    cfg.Topics,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: 0, 
	})
	return &Consumer{
		cfg:    cfg,
		repo:   repo,
		reader: reader,
		logger: logger,
	}, nil
}





func (c *Consumer) Run(ctx context.Context) error {
	defer c.reader.Close()

	buffer := make([]models.Event, 0, c.cfg.BatchSize)
	messages := make([]kafka.Message, 0, c.cfg.BatchSize)
	ticker := time.NewTicker(c.cfg.BatchInterval)
	defer ticker.Stop()

	flush := func() error {
		if len(buffer) == 0 {
			return nil
		}
		flushCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := c.repo.InsertEventBatch(flushCtx, buffer); err != nil {
			return err
		}
		if err := c.reader.CommitMessages(flushCtx, messages...); err != nil {
			return err
		}
		c.logger.Printf("consumer: flushed %d events", len(buffer))
		buffer = buffer[:0]
		messages = messages[:0]
		return nil
	}

	
	
	
	for {
		if ctx.Err() != nil {
			if err := flush(); err != nil {
				c.logger.Printf("consumer: final flush failed: %v", err)
			}
			return ctx.Err()
		}

		
		select {
		case <-ticker.C:
			if err := flush(); err != nil {
				c.logger.Printf("consumer: timed flush failed: %v", err)
			}
		default:
		}

		readCtx, cancel := context.WithTimeout(ctx, c.cfg.BatchInterval)
		msg, err := c.reader.FetchMessage(readCtx)
		cancel()
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				
				if fErr := flush(); fErr != nil {
					c.logger.Printf("consumer: idle flush failed: %v", fErr)
				}
				continue
			}
			if errors.Is(err, context.Canceled) {
				if fErr := flush(); fErr != nil {
					c.logger.Printf("consumer: final flush failed: %v", fErr)
				}
				return err
			}
			c.logger.Printf("consumer: fetch error: %v", err)
			continue
		}

		event, err := models.ParseEvent(msg.Value)
		if err != nil {
			
			c.logger.Printf("consumer: drop bad message topic=%s offset=%d: %v",
				msg.Topic, msg.Offset, err)
			if commitErr := c.reader.CommitMessages(ctx, msg); commitErr != nil {
				c.logger.Printf("consumer: commit bad message: %v", commitErr)
			}
			continue
		}

		buffer = append(buffer, event)
		messages = append(messages, msg)

		if len(buffer) >= c.cfg.BatchSize {
			if err := flush(); err != nil {
				c.logger.Printf("consumer: size-triggered flush failed: %v", err)
			}
		}
	}
}
