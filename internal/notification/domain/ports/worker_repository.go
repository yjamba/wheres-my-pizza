package ports

type WorkerRepository interface {
	GetAll() error
}
