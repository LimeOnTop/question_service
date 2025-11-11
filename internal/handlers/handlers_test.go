package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/qa-service/internal/logger"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/example/qa-service/internal/models"
)

func setupTest(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.Question{}, &models.Answer{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
	return db
}

func TestCreateAndGetQuestion(t *testing.T) {
	db := setupTest(t)
	log := logger.New("test")
	router := NewRouter(db, log)

	body := bytes.NewBufferString(`{"text":"What is Go?"}`)
	req := httptest.NewRequest(http.MethodPost, "/questions/", body)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rr.Code)
	}

	var created map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	id := created["id"]
	getReq := httptest.NewRequest(http.MethodGet, "/questions/"+toStringID(id), nil)
	getRR := httptest.NewRecorder()
	router.ServeHTTP(getRR, getReq)
	if getRR.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", getRR.Code)
	}
}

func TestAnswerFlow(t *testing.T) {
	db := setupTest(t)
	log := logger.New("test")
	router := NewRouter(db, log)

	// create question
	{
		req := httptest.NewRequest(http.MethodPost, "/questions/", bytes.NewBufferString(`{"text":"Q1"}`))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		if rr.Code != http.StatusCreated {
			t.Fatalf("create question: expected 201, got %d", rr.Code)
		}
	}

	// post answer
	{
		req := httptest.NewRequest(http.MethodPost, "/questions/1/answers/", bytes.NewBufferString(`{"user_id":"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa","text":"A1"}`))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		if rr.Code != http.StatusCreated {
			t.Fatalf("create answer: expected 201, got %d (%s)", rr.Code, rr.Body.String())
		}
	}

	// get question with answers
	{
		req := httptest.NewRequest(http.MethodGet, "/questions/1", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("get question: expected 200, got %d", rr.Code)
		}
		var q models.Question
		if err := json.Unmarshal(rr.Body.Bytes(), &q); err != nil {
			t.Fatalf("unmarshal question: %v", err)
		}
		if len(q.Answers) != 1 {
			t.Fatalf("expected 1 answer, got %d", len(q.Answers))
		}
	}
}

func toStringID(v any) string {
	switch x := v.(type) {
	case float64:
		return formatFloatZeroDecimal(x)
	case string:
		return x
	default:
		return "1"
	}
}

func formatFloatZeroDecimal(f float64) string {
	b, _ := json.Marshal(f)
	s := string(b)
	// trim quotes if any and trailing .0
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	for len(s) > 0 && (s[len(s)-1] == '0' || s[len(s)-1] == '.') {
		if s[len(s)-1] == '.' {
			s = s[:len(s)-1]
			break
		}
		s = s[:len(s)-1]
	}
	return s
}
