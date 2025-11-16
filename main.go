package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	storage := NewStorage("data.json")
	
	if err := storage.Load(); err != nil {
		log.Printf("Не удалось загрузить данные: %v", err)
	}
	
	server := NewServer(storage)
	
	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: server,
	}
	
	go func() {
		log.Println("Сервер запущен на http://localhost:8080")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка запуска сервера: %v", err)
		}
	}()
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	log.Println("Получен сигнал остановки, начинаем graceful shutdown...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("Ошибка при остановке сервера: %v", err)
	}
	
	log.Println("Ожидание завершения активных задач...")
	server.WaitForTasks()
	
	if err := storage.Save(); err != nil {
		log.Printf("Ошибка сохранения данных: %v", err)
	}
	
	log.Println("Сервер остановлен")
}

