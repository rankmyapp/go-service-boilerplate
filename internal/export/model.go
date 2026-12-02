// Package export is an EXAMPLE feature (module "example-export"): file
// exports (CSV, PDF, JPEG) streamed straight to the response, chosen by a
// strategy per format and source, plus a small Server-Sent Events demo.
// Strategies live in the csv, pdf and jpeg subpackages and are wired in
// cmd/api/modules.go.
package export

import (
	"context"
	"io"
)

// Format is the output file format.
type Format string

const (
	FormatCSV  Format = "csv"
	FormatPDF  Format = "pdf"
	FormatJPEG Format = "jpeg"
)

// Source is the kind of data being exported.
type Source string

const (
	SourceChart Source = "chart"
	SourceTable Source = "table"
)

// Request is an export request.
type Request struct {
	Format     Format `json:"format"              enum:"csv,pdf,jpeg"`
	SourceType Source `json:"source_type"         enum:"chart,table"`
	FileName   string `json:"file_name,omitempty"                     maxLength:"120"`
	Locale     string `json:"locale,omitempty"`
	Timezone   string `json:"timezone,omitempty"`
	Delimiter  string `json:"delimiter,omitempty"                     maxLength:"1"`
	Payload    any    `json:"payload"`
}

// File is a validated export, ready to be written.
type File struct {
	Name        string
	ContentType string
	// Write streams the file to w. It stops with ctx.Err() when ctx is done.
	Write func(ctx context.Context, w io.Writer) error
}

// Strategy validates a request and returns the file to stream. Validation
// happens in Prepare so that a bad payload answers 422 before any byte of
// the body is sent.
type Strategy interface {
	Prepare(req Request) (*File, error)
}

// Key selects a strategy.
type Key struct {
	Format Format
	Source Source
}
