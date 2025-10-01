package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/zozole1818/mdnotes/internal/notes"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type NoteHandler struct {
	ctx       context.Context
	svc       notes.Noter
	dirReader notes.DirReader
}

func NewNoteHandler(ctx context.Context, dr notes.DirReader, svc notes.Noter) *NoteHandler {
	return &NoteHandler{
		ctx:       ctx,
		svc:       svc,
		dirReader: dr,
	}
}

func (h *NoteHandler) GetQuote() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		quote := QuoteResponse{
			Quote: "Life is like a box of chocolates, you never know what you're going to get.",
		}

		writeResponse(w, http.StatusOK, quote)
	}
}

func (h *NoteHandler) CreateNote() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		b, err := io.ReadAll(r.Body)
		defer r.Body.Close()
		if err != nil {
			writeErrorResponse(w, http.StatusInternalServerError, "cannot read request body", err)
			return
		}
		dto := NoteDTO{}
		err = json.Unmarshal(b, &dto)
		if err != nil {
			writeErrorResponse(w, http.StatusBadRequest, "cannot parse request body", err)
			return
		}
		note, err := h.svc.Create(ctx, h.dirReader.GetFilePath(dto.Name), dto.Text)
		if err != nil {
			writeErrorResponse(w, http.StatusInternalServerError, "cannot create a note", err)
			return
		}
		writeResponse(w, http.StatusCreated, note)
	}
}

func (h *NoteHandler) GetOrReplaceNote() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if name == "" {
			writeErrorResponse(w, http.StatusBadRequest, "cannot parse path parameter", nil)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.getNote(name, w, r)
			return
		case http.MethodPut:
			h.replaceNote(name, w, r)
			return
		default:
			writeErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed", nil)
		}
	}
}

func (h *NoteHandler) getNote(name string, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	note, err := h.svc.Read(ctx, name)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "cannot retrieve note", err)
		return
	}
	writeResponse(w, http.StatusOK, note)
}

func (h *NoteHandler) replaceNote(name string, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	b, err := io.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "cannot read request body", err)
		return
	}
	dto := NoteDTO{}
	err = json.Unmarshal(b, &dto)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "cannot parse request body", err)
		return
	}
	if name != dto.Name {
		writeErrorResponse(w, http.StatusBadRequest, "name in path differ from name in the body", err)
	}

	note, err := h.svc.Replace(ctx, notes.Note{
		Name: h.dirReader.GetFilePath(dto.Name),
		Text: dto.Text,
	})
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "cannot update note", err)
		return
	}
	writeResponse(w, http.StatusOK, note)

}

func writeErrorResponse(w http.ResponseWriter, statusCode int, errorMessage string, err error) {
	if err == nil {
		err = errors.New(errorMessage)
	}
	slog.Error(errorMessage, "error", err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	err = json.NewEncoder(w).Encode(ErrResponse{Error: errorMessage, Timestamp: time.Now().Format(time.RFC3339)})
	if err != nil {
		slog.Error("error marshalling json", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

func writeResponse[T any](w http.ResponseWriter, statusCode int, data T) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		slog.Error("error marshalling json", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

// MethodWrapper wraps a handler function to validate HTTP method
func MethodWrapper(handler func(http.ResponseWriter, *http.Request), methods ...string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		found := false
		for _, method := range methods {
			if r.Method == method {
				found = true
				break
			}
		}
		if !found {
			writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
			return
		}
		handler(w, r)
	}
}
