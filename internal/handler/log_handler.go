package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/PROD-B2B-GGJ-Platform/log-aggregation-service/internal/service"
)

type LogHandler struct {
	service *service.LogAggregationService
}

func NewLogHandler(svc *service.LogAggregationService) *LogHandler {
	return &LogHandler{
		service: svc,
	}
}

func (h *LogHandler) IngestLogs(w http.ResponseWriter, r *http.Request) {
	var logs []service.LogEntry
	if err := json.NewDecoder(r.Body).Decode(&logs); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.IngestLogs(r.Context(), logs); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"ingested": len(logs),
	})
}

func (h *LogHandler) QueryLogs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	startStr := r.URL.Query().Get("start")
	endStr := r.URL.Query().Get("end")
	limitStr := r.URL.Query().Get("limit")

	start, _ := time.Parse(time.RFC3339, startStr)
	end, _ := time.Parse(time.RFC3339, endStr)
	limit, _ := strconv.Atoi(limitStr)

	if limit == 0 {
		limit = 100
	}

	logs, err := h.service.QueryLogs(r.Context(), query, start, end, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"logs": logs,
		"count": len(logs),
	})
}

func (h *LogHandler) StreamLogs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")

	logChan, err := h.service.StreamLogs(r.Context(), query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	for log := range logChan {
		data, _ := json.Marshal(log)
		w.Write([]byte("data: "))
		w.Write(data)
		w.Write([]byte("\n\n"))
		flusher.Flush()
	}
}

