package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/go-learning/students-api/internal/config"
	"github.com/go-learning/students-api/internal/types"
	_ "github.com/lib/pq"
)

type Postgres struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Postgres, error) {
	db, err := sql.Open("postgres", cfg.PostgresConnStr)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    age INTEGER NOT NULL
)`)

	return &Postgres{Db: db}, nil
}

func (s *Postgres) CreateStudent(name string, email string, age int) (int64, error) {

	var id int64

	err := s.Db.QueryRow(`INSERT INTO students (name, email, age) VALUES ($1, $2, $3) RETURNING id`, name, email, age).Scan(&id)
	if err != nil {
		return 0, err
	}

	if err != nil {
		return 0, err
	}

	return id, nil
}

func (s *Postgres) GetStudentById(id int64) (*types.Student, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var student types.Student
    err := s.Db.QueryRowContext(
        ctx,
        `SELECT id, name, email, age FROM students WHERE id = $1`,
        id,
    ).Scan(&student.ID, &student.Name, &student.Email, &student.Age)

    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("student with id %d not found", id)
        }
        return nil, fmt.Errorf("query error: %w", err)
    }
    return &student, nil
}

func (s *Postgres) GetAllStudents() ([]types.Student, error) {

	stmt, err := s.Db.Prepare(`SELECT * FROM students`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []types.Student

	for rows.Next() {
		var student types.Student
		err := rows.Scan(&student.ID, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}
