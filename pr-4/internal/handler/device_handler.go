package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"pr4-device-registry/internal/domain"
	"pr4-device-registry/internal/repository"
)

type DeviceHandler struct {
	repo repository.DeviceRepository
}

func NewDeviceHandler(repo repository.DeviceRepository) *DeviceHandler {
	return &DeviceHandler{repo: repo}
}

func (h *DeviceHandler) Routes(r chi.Router) {
	r.Route("/api/v1/devices", func(r chi.Router) {
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.getByID)
		})
	})
}

type deviceRequest struct {
	Name      string `json:"name"`
	IPAddress string `json:"ip_address"`
	Type      string `json:"type"`
	Status    string `json:"status"`
}

func (h *DeviceHandler) list(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.repo.GetAll())
}

func (h *DeviceHandler) create(w http.ResponseWriter, r *http.Request) {
	var req deviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.IPAddress == "" || req.Type == "" {
		http.Error(w, "fields 'name', 'ip_address' and 'type' are required", http.StatusBadRequest)
		return
	}

	device := domain.Device{
		ID:        generateID(),
		Name:      req.Name,
		IPAddress: req.IPAddress,
		Type:      req.Type,
		Status:    req.Status,
		UpdatedAt: time.Now(),
	}

	if err := h.repo.Create(device); err != nil {
		http.Error(w, "failed to store device", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, device)
}

func (h *DeviceHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	device, found := h.repo.GetByID(id)
	if !found {
		http.Error(w, "device not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, device)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
