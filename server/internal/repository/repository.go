package repository

type IReadRepository interface {
	syncTaskReadRepository
	syncRequestReadRepository
}

type IWriteRepository interface {
	syncTaskWriteRepository
	syncRequestWriteRepository
}

type IRepository interface {
	IReadRepository
	IWriteRepository
}
