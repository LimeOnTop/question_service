package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/example/qa-service/internal/models"
	"gorm.io/gorm"
)

type QuestionsHandler struct {
	db  *gorm.DB
	log *log.Logger
}

type createQuestionRequest struct {
	Text string `json:"text"`
}

func (h *QuestionsHandler) ListQuestions(w http.ResponseWriter, r *http.Request) {
	var items []models.Question
	if err := h.db.Order("id desc").Find(&items).Error; err != nil {
		h.log.Printf("list questions error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *QuestionsHandler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	var req createQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" {
		writeError(w, http.StatusBadRequest, "text is required")
		return
	}
	q := models.Question{
		Text:      req.Text,
		CreatedAt: time.Now().UTC(),
	}
	if err := h.db.Create(&q).Error; err != nil {
		h.log.Printf("create question error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, q)
}

func (h *QuestionsHandler) GetQuestion(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var q models.Question
	if err := h.db.Where("id = ?", id).Preload("Answers").First(&q).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		h.log.Printf("get question error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, q)
}

func (h *QuestionsHandler) DeleteQuestion(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	tx := h.db.Delete(&models.Question{}, id)
	if tx.Error != nil {
		h.log.Printf("delete question error: %v", tx.Error)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if tx.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
