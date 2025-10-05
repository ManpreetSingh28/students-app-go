package student

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-learning/students-api/internal/storage"
	"github.com/go-learning/students-api/internal/types"
	"github.com/go-learning/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func Create(storage storage.Storage) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Creating a new student")

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			response.ReturnJSON(w, http.StatusBadRequest, response.ReturnError(err))
			return
		}

		if err != nil {
			response.ReturnJSON(w, http.StatusBadRequest, response.ReturnError(err))
			return
		}

		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.ReturnJSON(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		lastId, err := storage.CreateStudent(
			student.Name,
			student.Email,
			student.Age,
		)

		slog.Info("Student created with", slog.Int64("id", lastId))

		if err != nil {
			response.ReturnJSON(w, http.StatusInternalServerError, err)
		}

		response.ReturnJSON(w, http.StatusCreated, map[string]int64{"id": lastId})

	}

}

func GetById(storage storage.Storage) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		slog.Info("Fetching a student by", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.ReturnJSON(w, http.StatusBadRequest, response.ReturnError(err))
			return
		}

		student, err := storage.GetStudentById(intId)
		if err != nil {
			response.ReturnJSON(w, http.StatusInternalServerError, response.ReturnError(err))
			return
		}

		response.ReturnJSON(w, http.StatusOK, student)

	}
}

func GetAll(storage storage.Storage) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Fetching all students")

		student, err := storage.GetAllStudents()
		if err != nil {
			response.ReturnJSON(w, http.StatusInternalServerError, response.ReturnError(err))
			return
		}

		response.ReturnJSON(w, http.StatusOK, student)
	}
}

// func CreateBatch(storage storage.Storage) http.HandlerFunc {

// 	return func (w http.ResponseWriter, r *http.Request)  {
// 		slog.Info("Creating a batch of students")

// 		var student types.Student

// 		err := json.NewDecoder(r.Body).Decode(&student)

// 		if errors.Is(err, io.EOF) {
// 			response.ReturnJSON(w, http.StatusBadRequest, response.ReturnError(err))
// 			return
// 		}

// 		if err != nil {
// 			response.ReturnJSON(w, http.StatusBadRequest, response.ReturnError(err))
// 			return
// 		}

// 		if err := validator.New().Struct(student); err != nil {
// 			validateErrs := err.(validator.ValidationErrors)
// 			response.ReturnJSON(w, http.StatusBadRequest, response.ValidationError(validateErrs))
// 			return
// 		}

// 		lastId, err := storage.CreateStudent(
// 			student.Name,
// 			student.Email,
// 			student.Age,
// 		)

// 		slog.Info("Student created with", slog.Int64("id", lastId))

// 		if err != nil {
// 			response.ReturnJSON(w, http.StatusInternalServerError, err)
// 		}

// 	}
// }
