package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"pr5-incident-tracker/dto"
	"pr5-incident-tracker/model"
)

type IncidentHandler struct {
	DB *gorm.DB
}

func NewIncidentHandler(db *gorm.DB) *IncidentHandler {
	return &IncidentHandler{DB: db}
}

func (h *IncidentHandler) Create(c *gin.Context) {
	var body dto.CreateIncidentDTO
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	incident := model.Incident{
		Title:       body.Title,
		Description: body.Description,
		Priority:    body.Priority,
		Status:      "open",
	}

	if err := h.DB.Create(&incident).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, incident)
}

func (h *IncidentHandler) List(c *gin.Context) {
	var incidents []model.Incident
	if err := h.DB.Find(&incidents).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, incidents)
}
