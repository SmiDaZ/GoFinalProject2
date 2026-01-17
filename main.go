package main

import (
	"log"
	"net/http"
	"os"

	"github.com/SmiDaZ/GoFinalProject/pkg/api"
	"github.com/SmiDaZ/GoFinalProject/pkg/db"
	"github.com/SmiDaZ/GoFinalProject/pkg/utils"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Panicf("Some error occured. Err: %s", err)
	}
	database, err := db.CreateDB()
	if err != nil {
		panic(err)
	}
	defer database.Close()
	storage := db.NewTaskStorage(database)
	service := utils.NewTaskService(storage)
	web_server_port := os.Getenv("TODO_PORT")
	mux := chi.NewRouter()
	mux.Handle("/*", http.FileServer(http.Dir("./web")))

	mux.Post("/api/task", api.HandleAddTask(service))
	mux.Get("/api/task", api.HandleGetTask(service))
	mux.Put("/api/task", api.HandleUpdateTask(service))
	mux.Delete("/api/task", api.HandleDeleteTask(service))
	mux.Post("/api/task/done", api.HandleTaskDone(service))

	mux.Get("/api/tasks", api.HandleGetTasks(service))

	mux.Get("/api/nextdate", api.HandleNextDate)

	err = http.ListenAndServe(":"+web_server_port, mux)
	if err != nil {
		panic(err)
	}
}
