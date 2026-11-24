// Package api holds the routes. Handlers stay thin: they decode the request, build domain
// types from the store package, call Store methods and encode the answer.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"tickly/backend/internal/store"
)

// MaxBodyBytes is the largest request body the API reads.
const MaxBodyBytes = 1 << 20

type itemJSON struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type createItemRequest struct {
	Name string `json:"name"`
}

// New returns the API's handler. Everything it offers sits under /v1/, and /healthz sits
// outside it for the Kubernetes probes.
func New(s store.Store, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Ping(r.Context()); err != nil {
			log.Error("store ping failed", "err", err)
			writeProblem(w, http.StatusServiceUnavailable, "Service Unavailable", "")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/items", func(w http.ResponseWriter, r *http.Request) {
		items, err := s.ListItems(r.Context())
		if err != nil {
			storeFailed(w, log, err)
			return
		}
		out := make([]itemJSON, 0, len(items))
		for _, item := range items {
			out = append(out, toJSON(item))
		}
		writeJSON(w, http.StatusOK, out)
	})
	mux.HandleFunc("POST /v1/items", func(w http.ResponseWriter, r *http.Request) {
		var req createItemRequest
		if !decode(w, r, &req) {
			return
		}
		name, err := store.NewItemName(req.Name)
		if err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "Unprocessable Content", err.Error())
			return
		}
		item, err := s.CreateItem(r.Context(), name)
		if err != nil {
			storeFailed(w, log, err)
			return
		}
		writeJSON(w, http.StatusCreated, toJSON(item))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, http.StatusNotFound, "Not Found", "no route for "+r.Method+" "+r.URL.Path)
	})
	return logRequests(log, mux)
}

func toJSON(item store.Item) itemJSON {
	return itemJSON{ID: item.ID, Name: item.Name, CreatedAt: item.CreatedAt}
}

// decode reads one JSON object with no unknown fields. It writes the problem and returns
// false when the body is not that.
func decode(w http.ResponseWriter, r *http.Request, into any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeProblem(w, http.StatusRequestEntityTooLarge, "Content Too Large", "")
			return false
		}
		writeProblem(w, http.StatusBadRequest, "Bad Request", "the body must be one JSON object: "+err.Error())
		return false
	}
	if dec.More() {
		writeProblem(w, http.StatusBadRequest, "Bad Request", "the body must be one JSON object")
		return false
	}
	return true
}

// storeFailed logs the cause and tells the caller nothing about it.
func storeFailed(w http.ResponseWriter, log *slog.Logger, err error) {
	log.Error("store call failed", "err", err)
	writeProblem(w, http.StatusInternalServerError, "Internal Server Error", "")
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func logRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/healthz" && rec.status == http.StatusOK {
			return // the probes call it every few seconds
		}
		log.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration", time.Since(start))
	})
}
