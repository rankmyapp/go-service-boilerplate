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
	ErrInvalidChartPayload = apperr.New(apperr.KindInvalid, "invalid chart payload")
)

type chartStrategy struct{}

type chartPayload struct {
	Categories []string      `json:"categories"`
	Series     []chartSeries `json:"series"`
}

type chartSeries struct {
	Name   string    `json:"name"`
	Values []float64 `json:"values"`
}

func NewChartStrategy() *chartStrategy {
	return &chartStrategy{}
}

// Prepare implements export.Strategy.
func (s *chartStrategy) Prepare(req export.Request) (*export.File, error) {
	delimiter, err := delimiterRune(req.Delimiter)
	if err != nil {
		return nil, err
	}
	payload, err := decodeChartPayload(req.Payload)
	if err != nil {
		return nil, err
	}
	return &export.File{
		Name:        ensureCSVFileName(req.FileName, "chart_export.csv"),
		ContentType: contentType,
		Write: func(ctx context.Context, w io.Writer) error {
			return writeRows(ctx, w, delimiter, chartRows(payload))
		},
	}, nil
}

func decodeChartPayload(raw interface{}) (*chartPayload, error) {
	var encoded []byte

	switch v := raw.(type) {
	case nil:
		return nil, fmt.Errorf("%w: payload is required", ErrInvalidChartPayload)
	case json.RawMessage:
		encoded = v
	case []byte:
		encoded = v
	default:
		var err error
		encoded, err = json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("%w: malformed json", ErrInvalidChartPayload)
		}
	}

	var payload chartPayload
	if err := json.Unmarshal(encoded, &payload); err != nil {
		return nil, fmt.Errorf("%w: malformed json", ErrInvalidChartPayload)
	}

	if len(payload.Categories) == 0 {
		return nil, fmt.Errorf("%w: categories is required", ErrInvalidChartPayload)
	}
	if len(payload.Series) == 0 {
		return nil, fmt.Errorf("%w: series is required", ErrInvalidChartPayload)
	}

	for idx, series := range payload.Series {
		if strings.TrimSpace(series.Name) == "" {
			return nil, fmt.Errorf("%w: series[%d].name is required", ErrInvalidChartPayload, idx)
		}
		if len(series.Values) != len(payload.Categories) {
			return nil, fmt.Errorf(
				"%w: series[%d].values length must match categories length",
				ErrInvalidChartPayload,
				idx,
			)
		}
	}

	return &payload, nil
}

func chartRows(payload *chartPayload) iter.Seq[[]string] {
	return func(yield func([]string) bool) {
		header := make([]string, 0, len(payload.Series)+1)
		header = append(header, "category")
		for _, series := range payload.Series {
			header = append(header, strings.TrimSpace(series.Name))
		}
		if !yield(header) {
			return
		}
		for row := range payload.Categories {
			record := make([]string, 0, len(payload.Series)+1)
			record = append(record, payload.Categories[row])
			for _, series := range payload.Series {
				record = append(record, strconv.FormatFloat(series.Values[row], 'f', -1, 64))
			}
			if !yield(record) {
				return
			}
		}
	}
}

func delimiterRune(delimiter string) (rune, error) {
	if delimiter == "" {
		return ',', nil
	}

	runes := []rune(delimiter)
	if len(runes) == 1 {
		return runes[0], nil
	}
	return 0, fmt.Errorf("%w: delimiter must have a single character", ErrInvalidChartPayload)
}

func ensureCSVFileName(fileName string, fallback string) string {
	trimmed := strings.TrimSpace(fileName)
	if trimmed == "" {
		return fallback
	}
	if strings.HasSuffix(strings.ToLower(trimmed), ".csv") {
		return trimmed
	}
	return trimmed + ".csv"
}
