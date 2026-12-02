package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"pr4-device-registry/internal/handler"
	"pr4-device-registry/internal/repository"
)

func main() {
	log.Println("=== Мережевий реєстр пристроїв (Device Registry API) ===")

	repo := repository.NewMemoryDeviceRepository()
	log.Println("[СЕРВЕР] Ініціалізація сховища даних (sync.RWMutex: active)")

	router := chi.NewRouter()
	handler.NewDeviceHandler(repo).Routes(router)
	log.Println("[СЕРВЕР] Маршрути Chi змонтовано на префіксі /api/v1/devices")

	log.Println("[СЕРВЕР] HTTP-сервер запущено на порту :8080...")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("[СЕРВЕР] помилка запуску: %v", err)
	}
}
