package notes

import (
	"context"
	"fmt"
	"os"
)

type Storage interface {
	Save(ctx context.Context, n Note) error
	Read(ctx context.Context, name string) (Note, error)
}
type FileStorage struct {
}

func (fs *FileStorage) Save(_ context.Context, n Note) error {
	f, err := os.Create(n.Name)
	if err != nil {
		return fmt.Errorf("could not create file %q: %w", n.Name, err)
	}
	defer f.Close()
	_, err = f.WriteString(n.Text)
	if err != nil {
		return fmt.Errorf("could not write file %q: %w", n.Name, err)
	}
	return nil
}

func (fs *FileStorage) Read(_ context.Context, name string) (Note, error) {
	bytes, err := os.ReadFile(name)
	if err != nil {
		return Note{}, fmt.Errorf("could not read file %q: %w", name, err)
	}
	return Note{Name: name, Text: string(bytes)}, nil
}
