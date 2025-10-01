package handlers

import (
	"context"
	"github.com/zozole1818/mdnotes/internal/notes"
	"html/template"
	"net/http"
	"path/filepath"
)

var (
	templates = template.Must(template.ParseFiles("templates/index.html"))
)

type PageData struct {
	Title       string
	Notes       []string
	DirName     string
	CurrentNote NoteWrap
}

type NoteWrap struct {
	Note     notes.Note
	BaseName string
}

type UiHandler struct {
	ctx       context.Context
	dirReader notes.DirReader
	noter     notes.Noter
}

func NewUiHandler(ctx context.Context, dr notes.DirReader, n notes.Noter) *UiHandler {
	return &UiHandler{
		ctx:       ctx,
		dirReader: dr,
		noter:     n,
	}
}

func (h *UiHandler) Index() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		var currentNote string
		var note notes.Note
		var err error
		queries := r.URL.Query()
		if queries.Has("note") {
			currentNote = queries.Get("note")
			note, err = h.noter.Read(r.Context(), h.dirReader.GetFilePath(currentNote))
			if err != nil {
				if err != nil {
					writeErrorResponse(w, http.StatusInternalServerError, "error reading dir content", err)
					return
				}
			}
		}

		fileNames, err := h.dirReader.GetAllFileNames()
		if err != nil {
			writeErrorResponse(w, http.StatusInternalServerError, "error reading dir content", err)
			return
		}

		pd := &PageData{
			Title:   "My Notes",
			Notes:   fileNames,
			DirName: h.dirReader.GetDir(),
			CurrentNote: NoteWrap{
				Note:     note,
				BaseName: filepath.Base(note.Name),
			},
		}

		err = templates.ExecuteTemplate(w, "index.html", pd)
		if err != nil {
			writeErrorResponse(w, http.StatusInternalServerError, "error templating index", err)
			return
		}
	}
}
