package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/armanrahman1999/student-api/internal/storage"
	"github.com/armanrahman1999/student-api/internal/types"
	"github.com/armanrahman1999/student-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func New(store storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			return
		}
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		//request validation

		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		lastId, err := store.CreateStudent(
			student.Name,
			student.Email,
			student.Age,
		)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		slog.Info("user created successfully", slog.Int64("userId", lastId))
		slog.Info("Creating a student")
		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})

	}
}

func GetById(store storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("Getting a student", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		student, err := store.GetStudentById(intId)

		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, storage.ErrStudentNotFound) {
				status = http.StatusNotFound
			}
			response.WriteJson(w, status, response.GeneralError(err))
			return
		}
		response.WriteJson(w, http.StatusOK, student)
	}

}
func UpdateStudent(store storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("Updating a student", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil || intId <= 0 {
			if err == nil {
				err = fmt.Errorf("id must be a positive integer")
			}
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		var student types.Student
		err = json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			return
		}
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		if err := validator.New().Struct(student); err != nil {
			validateErrs, ok := err.(validator.ValidationErrors)
			if !ok {
				response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
				return
			}
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		updatedStudent, err := store.UpdateStudent(intId, student.Name, student.Email, student.Age)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, storage.ErrStudentNotFound) {
				status = http.StatusNotFound
			}
			response.WriteJson(w, status, response.GeneralError(err))
			return
		}
		response.WriteJson(w, http.StatusOK, updatedStudent)
	}
}
func DeleteStudent(store storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("Deleting a student", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil || intId <= 0 {
			if err == nil {
				err = fmt.Errorf("id must be a positive integer")
			}
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		deletedId, err := store.DeleteStudent(intId)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, storage.ErrStudentNotFound) {
				status = http.StatusNotFound
			}
			response.WriteJson(w, status, response.GeneralError(err))
			return
		}
		response.WriteJson(w, http.StatusOK, map[string]int64{"id": deletedId})
	}

}

func GetAll(store storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Getting all the students")

		students, err := store.GetAllStudents()

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
		}
		response.WriteJson(w, http.StatusOK, students)

	}
}
