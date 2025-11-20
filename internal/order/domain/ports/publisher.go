package ports

type Publisher interface {
	Publish(exchange, key string, body []byte) error
	Close() error
}
