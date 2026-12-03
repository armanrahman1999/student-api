package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/armanrahman1999/student-api/internal/config"
	"github.com/armanrahman1999/student-api/internal/types"
	_ "github.com/mattn/go-sqlite3"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error){
	db, err := sql.Open("sqlite3", cfg.StoragePath)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER
	)`)

	if err != nil {
		return nil, err
	}

	return  &Sqlite{
		Db: db,
	}, nil
}
func (s *Sqlite)  CreateStudent(name string, email string, age int) (int64, error){

	stmt, err :=s.Db.Prepare("INSERT INTO students (name, email, age) VALUES (?, ?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	result, err := stmt.Exec(name, email, age)

	if err != nil {
		return 0, err 
	}
	lastId, err := result.LastInsertId()
	if err!= nil {
		return 0, err
	}

	return lastId, nil
}

func (s *Sqlite)  GetStudentById(id int64) (types.Student, error){
		stmt, err :=s.Db.Prepare("SELECT * FROM students WHERE id = ? LIMIT 1")

		if err != nil {
			return types.Student{}, nil
		}

		defer stmt.Close()

		var student types.Student

		err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
			if err == sql.ErrNoRows {
				
				return types.Student{}, fmt.Errorf("No student found with id %d", id)

			}
			return types.Student{}, fmt.Errorf("query error %w", err)
		}

		return student, nil

}
func (s *Sqlite)  UpdateStudent(id int64, name, email string, age int ) (types.Student, error){
		
		stmt, err :=s.Db.Prepare("UPDATE students SET name = ? email = ? age = ? where id = ? LIMIT 1")

		if err != nil {
			return types.Student{}, fmt.Errorf("Student doesnt exist")
		}

		defer stmt.Close()

		var student types.Student

		result, err := stmt.Exec(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
		
			return types.Student{}, fmt.Errorf("query error %w", err)
		}

		rows, err := result.RowsAffected()
		if err != nil {
			
			return types.Student{}, fmt.Errorf("query error %w", err)

		}
		if rows == 0 {
			return types.Student{}, fmt.Errorf("No student with id")

		}



		return s.GetStudentById(id)

}
func (s *Sqlite)  DeleteStudent(id int64) (int64, error){
		stmt, err :=s.Db.Prepare("DELETE FROM students WHERE id = ? ")

		if err != nil {
			return id, nil
		}

		defer stmt.Close()


		result ,err := stmt.Exec(id)
		if err != nil {
		
			return id, fmt.Errorf("query error %w", err)
		}

		rows, err := result.RowsAffected()
		if err != nil {
			
			return id, fmt.Errorf("query error %w", err)

		}
		if rows == 0 {
			return id, fmt.Errorf("No student with id")

		}

		return id, nil

}

func (s *Sqlite) GetAllStudents() ([]types.Student, error){
	stmt, err := s.Db.Prepare("SELECT * FROM students")


	if err != nil {
    return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}

    students := make([]types.Student, 0)

	for rows.Next() {
		var student types.Student

		err := rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)

		if err != nil {
            return nil, err
        }

		students = append(students, student)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return students, nil


}

