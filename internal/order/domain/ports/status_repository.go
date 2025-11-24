package ports

type StatusRepository interface {
	Save(status string) error
}
