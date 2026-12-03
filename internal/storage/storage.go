package storage

import (
	"errors"

	"github.com/armanrahman1999/student-api/internal/types"
)

var ErrStudentNotFound = errors.New("student not found")

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetAllStudents() ([]types.Student, error)
	GetStudentById(id int64) (types.Student, error)
	UpdateStudent(id int64, name, email string, age int) (types.Student, error)
	DeleteStudent(id int64) (int64, error)
}
