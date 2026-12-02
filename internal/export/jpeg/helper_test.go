package jpeg

import (
	"bytes"
	"context"

	"github.com/rankmyapp/go-service-boilerplate/internal/export"
)

type written struct {
	FileName    string
	ContentType string
	Data        []byte
}

// generate runs Prepare and then streams the file into memory.
func generate(ctx context.Context, s export.Strategy, req export.Request) (*written, error) {
	f, err := s.Prepare(req)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := f.Write(ctx, &buf); err != nil {
		return nil, err
	}
	return &written{FileName: f.Name, ContentType: f.ContentType, Data: buf.Bytes()}, nil
}
