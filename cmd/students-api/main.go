package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/armanrahman1999/student-api/internal/config"
	"github.com/armanrahman1999/student-api/internal/http/handlers/student"
	"github.com/armanrahman1999/student-api/internal/storage/sqlite"
)

func main() {
	//load config
	cfg := config.MustLoad()
	//db setup

	storage ,err:=sqlite.New(cfg)
	if err != nil{
		log.Fatal(err)
	}

	slog.Info("storage initialized", slog.String("env", cfg.Env))
	//setup router
	router := http.NewServeMux()

	

	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students", student.GetAll(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("PATCH /api/students/{id}", student.UpdateStudent(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteStudent(storage))

	//setup server

	server := http.Server {
		Addr: cfg.Addr,
		Handler: router,
	}

	slog.Info("Server running at port", slog.String("address",cfg.Addr) )

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func(){
		err:= server.ListenAndServe()
		if err != nil{
		log.Fatal("Failed to start server")
		}
	}()

	<- done

	slog.Info("Shutting down the server")

	ctx , cancel :=context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil{
		slog.Error("Failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("Server shutdown successfully")

}