package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/example/saweriax/internal/models"
	"github.com/example/saweriax/internal/sse"
)

type Handlers struct {
	DB       *gorm.DB
	Hub      *sse.Hub
	MediaDir string
}

func New(db *gorm.DB, hub *sse.Hub, mediaDir string) *Handlers {
	return &Handlers{DB: db, Hub: hub, MediaDir: mediaDir}
}

func (h *Handlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC()})
}

func (h *Handlers) GetCreator(c *gin.Context) {
	slug := c.Param("slug")
	var creator models.Creator
	if err := h.DB.Where("slug = ?", slug).First(&creator).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "creator not found"})
		return
	}
	c.JSON(http.StatusOK, creator)
}

type DonationInput struct {
	DonorName string `json:"donorName" binding:"required"`
	Amount    int64  `json:"amount" binding:"required,gte=1"`
	Message   string `json:"message"`
	MediaURL  string `json:"mediaUrl"`
}

func (h *Handlers) CreateDonation(c *gin.Context) {
	slug := c.Param("slug")
	var creator models.Creator
	if err := h.DB.Where("slug = ?", slug).First(&creator).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "creator not found"})
		return
	}
	var in DonationInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	d := models.Donation{CreatorID: creator.ID, DonorName: strings.TrimSpace(in.DonorName), Amount: in.Amount, Message: strings.TrimSpace(in.Message), MediaURL: in.MediaURL}
	if err := h.DB.Create(&d).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create donation"})
		return
	}
	payload, _ := json.Marshal(gin.H{"type": "donation", "data": d})
	h.Hub.Publish("creator:"+slug, payload)
	c.JSON(http.StatusCreated, d)
}

func (h *Handlers) SubscribeOverlay(c *gin.Context) {
	slug := c.Param("slug")
	ch := h.Hub.Subscribe("creator:" + slug)
	defer h.Hub.Unsubscribe("creator:"+slug, ch)

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.WriteHeader(http.StatusOK)

	c.Stream(func(w io.Writer) bool {
		if msg, ok := <-ch; ok {
			c.SSEvent("message", string(msg))
			return true
		}
		return false
	})
}

func (h *Handlers) UploadMedia(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	filename := filepath.Base(file.Filename)
	path := filepath.Join(h.MediaDir, filename)
	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": "/media/" + filename})
}
