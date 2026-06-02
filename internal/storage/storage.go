package storage

import "github.com/itsayu/students-api/internal/types"

type Storage interface {
	// CreateStudent creates a new student in the storage
	CreateStudent(name, email string, age int) (int64, error)

	// GetStudentById gets a student by id from the storage
	GetStudentById(id int64) (types.Student, error)

	// GetStudents gets the list of students from the storage
	GetStudents() ([]types.Student, error)

	// UpdateStudent updates a student in the storage
	UpdateStudent(id int64, name, email string, age int) (types.Student, error)

	// DeleteStudent deletes a student from the storage
	DeleteStudent(id int64) error
}
