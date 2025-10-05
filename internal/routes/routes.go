package routes

import (
	"net/http"

	"github.com/go-learning/students-api/internal/http/handlers/student"
	"github.com/go-learning/students-api/internal/storage"
)

func SetupRoutes(router *http.ServeMux, storage storage.Storage) {
	router.HandleFunc("POST /api/student", student.Create(storage))
	router.HandleFunc("GET /api/student/{id}", student.GetById(storage))
	router.HandleFunc("GET /api/student", student.GetAll(storage))
	// router.HandleFunc("POST /api/student/batch", student.CreateBatch(storage))
}
