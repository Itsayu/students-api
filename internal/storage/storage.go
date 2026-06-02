package storage

type Storage interface {
	// CreateStudent creates a new student in the storage
	CreateStudent(name, email string, age int) (int64, error)
}
