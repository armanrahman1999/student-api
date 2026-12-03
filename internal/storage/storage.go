package storage

import "github.com/armanrahman1999/student-api/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetAllStudents() ([]types.Student, error)
	GetStudentById(id int64) (types.Student, error)
	UpdateStudent(id int64, name, email string, age int ) (types.Student, error)
	DeleteStudent(id int64 ) (int64, error)
}



