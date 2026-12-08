package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/Revolte0/task-manager/internal/model"
	"github.com/Revolte0/task-manager/internal/repository"
	"github.com/Revolte0/task-manager/internal/service"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	dsn := "host=localhost port=5432 user=user password=secret dbname=otus sslmode=disable"
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Error connection: %v", err)

	}

	defer db.Close()
	err = db.Ping()

	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	repo := repository.NewPostgresRepo(db)
	taskService := service.NewTaskService(repo)
	task := model.Task{ID: 1, Title: "Test", Completed: false}
	err = repo.Save(task)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	err = taskService.CompleteTask(context.Background(), 1)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	updateTask, err := repo.GetByID(1)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	fmt.Printf("Result: %+v\n", updateTask)
}
