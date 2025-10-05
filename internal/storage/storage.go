package storage

import (
	"github.com/go-learning/students-api/internal/types"
)

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (*types.Student, error)
	GetAllStudents() ([]types.Student, error)
	// CreateMultipleStudents(students []types.Student) ([]int64, error)
}
