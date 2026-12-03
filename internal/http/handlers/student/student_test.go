package student

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/armanrahman1999/student-api/internal/config"
	studentstorage "github.com/armanrahman1999/student-api/internal/storage"
	"github.com/armanrahman1999/student-api/internal/storage/sqlite"
)

func TestNewRejectsMissingEmail(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"Taylor","age":20}`))
	recorder := httptest.NewRecorder()

	New(nil).ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestUpdateAndDeleteStudent(t *testing.T) {
	store, err := sqlite.New(&config.Config{StoragePath: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	store.Db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := store.Db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	id, err := store.CreateStudent("Taylor", "old@example.com", 20)
	if err != nil {
		t.Fatal(err)
	}

	updateReq := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/students/%d", id),
		strings.NewReader(`{"name":"Taylor","email":"new@example.com","age":21}`))
	updateReq.SetPathValue("id", fmt.Sprint(id))
	updateRec := httptest.NewRecorder()
	UpdateStudent(store).ServeHTTP(updateRec, updateReq)

	if updateRec.Code != http.StatusOK {
		t.Fatalf("update status = %d, want %d; body: %s", updateRec.Code, http.StatusOK, updateRec.Body)
	}
	updated, err := store.GetStudentById(id)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Email != "new@example.com" || updated.Age != 21 {
		t.Errorf("updated student = %+v, want new email and age", updated)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/students/%d", id), nil)
	deleteReq.SetPathValue("id", fmt.Sprint(id))
	deleteRec := httptest.NewRecorder()
	DeleteStudent(store).ServeHTTP(deleteRec, deleteReq)

	if deleteRec.Code != http.StatusOK {
		t.Fatalf("delete status = %d, want %d; body: %s", deleteRec.Code, http.StatusOK, deleteRec.Body)
	}
	if _, err := store.GetStudentById(id); !errors.Is(err, studentstorage.ErrStudentNotFound) {
		t.Errorf("lookup after delete error = %v, want ErrStudentNotFound", err)
	}
}
