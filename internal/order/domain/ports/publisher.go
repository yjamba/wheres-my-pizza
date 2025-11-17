package ports

import "context"

type Publisher interface {
	Publish(ctx context.Context, queue string, message []byte) error
	Close() error
}
