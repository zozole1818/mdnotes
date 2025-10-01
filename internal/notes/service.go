package notes

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

var (
	ErrNotFound = errors.New("note not found")
)

type Note struct {
	Name string
	Text string
}

type Noter interface {
	Read(ctx context.Context, name string) (Note, error)
	Create(ctx context.Context, name string, text string) (Note, error)
	Replace(ctx context.Context, note Note) (Note, error)
}

type MdNoter struct {
	storage Storage

	cache map[string]*Note
}

func NewMdNoter(s Storage) Noter {
	return &MdNoter{
		storage: s,
		cache:   make(map[string]*Note),
	}
}

func (m *MdNoter) Read(ctx context.Context, name string) (Note, error) {
	slog.Info("retrieving note", "name", name)
	if note, ok := m.cache[name]; ok {
		slog.Debug("found in cache", "name", name)
		return *note, nil
	}
	note, err := m.storage.Read(ctx, name)
	if err != nil {
		return Note{}, fmt.Errorf("error retrieving note %s: %w", name, err)
	}
	m.cache[name] = &note
	return note, nil
}

func (m *MdNoter) Create(ctx context.Context, name string, text string) (Note, error) {
	slog.Info("creating note", "name", name)
	n := Note{
		Name: name,
		Text: text,
	}
	if err := m.storage.Save(ctx, n); err != nil {
		slog.Error("failed to save note", "error", err)
		return Note{}, err
	}
	m.cache[name] = &n
	return n, nil
}

func (m *MdNoter) Replace(ctx context.Context, note Note) (Note, error) {
	slog.Info("replacing note", "name", note.Name)
	if _, ok := m.cache[note.Name]; ok {
		return m.Create(ctx, note.Name, note.Text)
	}
	return Note{}, ErrNotFound
}

type DirReader struct {
	dirName string
}

func NewDirReader(dirName string) DirReader {
	return DirReader{dirName}
}

func (r DirReader) GetAllFileNames() ([]string, error) {
	entries, err := os.ReadDir(r.dirName)
	if err != nil {
		return nil, fmt.Errorf("error reading dir %s: %w", r.dirName, err)
	}
	result := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			result = append(result, entry.Name())
		}
	}
	return result, nil
}

func (r DirReader) GetFilePath(fName string) string {
	return filepath.Join(r.dirName, fName)
}

func (r DirReader) GetDir() string {
	return r.dirName
}
