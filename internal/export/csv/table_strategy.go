package csv

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"strconv"
	"strings"

	"github.com/rankmyapp/go-service-boilerplate/internal/export"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/apperr"
)

var (
	ErrInvalidTablePayload = apperr.New(apperr.KindInvalid, "invalid table payload")
)

type tableStrategy struct{}

type tablePayload struct {
	Columns []string        `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
}

func NewTableStrategy() *tableStrategy {
	return &tableStrategy{}
}

// Prepare implements export.Strategy.
func (s *tableStrategy) Prepare(req export.Request) (*export.File, error) {
	delimiter, err := delimiterRune(req.Delimiter)
	if err != nil {
		return nil, err
	}
	payload, err := decodeTablePayload(req.Payload)
	if err != nil {
		return nil, err
	}
	return &export.File{
		Name:        ensureCSVFileName(req.FileName, "table_export.csv"),
		ContentType: contentType,
		Write: func(ctx context.Context, w io.Writer) error {
			return writeRows(ctx, w, delimiter, tableRows(payload))
		},
	}, nil
}

func decodeTablePayload(raw interface{}) (*tablePayload, error) {
	var encoded []byte

	switch v := raw.(type) {
	case nil:
		return nil, fmt.Errorf("%w: payload is required", ErrInvalidTablePayload)
	case json.RawMessage:
		encoded = v
	case []byte:
		encoded = v
	default:
		var err error
		encoded, err = json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("%w: malformed json", ErrInvalidTablePayload)
		}
	}

	var payload tablePayload
	if err := json.Unmarshal(encoded, &payload); err != nil {
		return nil, fmt.Errorf("%w: malformed json", ErrInvalidTablePayload)
	}

	if len(payload.Columns) == 0 {
		return nil, fmt.Errorf("%w: columns is required", ErrInvalidTablePayload)
	}

	for idx, col := range payload.Columns {
		if strings.TrimSpace(col) == "" {
			return nil, fmt.Errorf("%w: columns[%d] is required", ErrInvalidTablePayload, idx)
		}
	}

	for idx, row := range payload.Rows {
		if len(row) != len(payload.Columns) {
			return nil, fmt.Errorf(
				"%w: rows[%d] length must match columns length",
				ErrInvalidTablePayload,
				idx,
			)
		}
	}

	return &payload, nil
}

func tableRows(payload *tablePayload) iter.Seq[[]string] {
	return func(yield func([]string) bool) {
		if !yield(payload.Columns) {
			return
		}
		for _, row := range payload.Rows {
			record := make([]string, 0, len(row))
			for _, cell := range row {
				record = append(record, tableCellToString(cell))
			}
			if !yield(record) {
				return
			}
		}
	}
}

func tableCellToString(v interface{}) string {
	switch cell := v.(type) {
	case nil:
		return ""
	case string:
		return cell
	case float64:
		return strconv.FormatFloat(cell, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(cell)
	default:
		return fmt.Sprintf("%v", cell)
	}
}
