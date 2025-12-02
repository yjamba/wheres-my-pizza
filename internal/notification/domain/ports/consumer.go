package ports

type Consumer interface {
	Consume(message []byte) error
}
