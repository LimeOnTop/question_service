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

type AnswersHandler struct {
	db  *gorm.DB
	log *log.Logger
}

type createAnswerRequest struct {
	UserID string `json:"user_id"`
	Text   string `json:"text"`
}

func (h *AnswersHandler) CreateAnswer(w http.ResponseWriter, r *http.Request, questionIDStr string) {
	qid, err := strconv.ParseInt(questionIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid question id")
		return
	}
	// ensure question exists
	var exists bool
	if err := h.db.
		Raw("select exists(select 1 from questions where id = ?) as exists", qid).
		Scan(&exists).Error; err != nil {
		h.log.Printf("check question exists error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !exists {
		writeError(w, http.StatusBadRequest, "question not found")
		return
	}

	var req createAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	req.UserID = strings.TrimSpace(req.UserID)
	req.Text = strings.TrimSpace(req.Text)
	if req.UserID == "" || req.Text == "" {
		writeError(w, http.StatusBadRequest, "user_id and text are required")
		return
	}
	ans := models.Answer{
		QuestionID: qid,
		UserID:     req.UserID,
		Text:       req.Text,
		CreatedAt:  time.Now().UTC(),
	}
	if err := h.db.Create(&ans).Error; err != nil {
		h.log.Printf("create answer error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, ans)
}

func (h *AnswersHandler) GetAnswer(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var ans models.Answer
	if err := h.db.First(&ans, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		h.log.Printf("get answer error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, ans)
}

func (h *AnswersHandler) DeleteAnswer(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	tx := h.db.Delete(&models.Answer{}, id)
	if tx.Error != nil {
		h.log.Printf("delete answer error: %v", tx.Error)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if tx.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
