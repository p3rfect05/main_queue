package queue_service

type Service struct {
}

type Storage interface {
}

func New(storage Storage) *Service {
	return &Service{}
}
