package csv

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rankmyapp/go-service-boilerplate/internal/export"
)

func TestGenerateTable_Success(t *testing.T) {
	strategy := NewTableStrategy()

	req := export.Request{
		Format:     export.FormatCSV,
		SourceType: export.SourceTable,
		Delimiter:  ",",
		Payload: map[string]any{
			"columns": []any{"name", "email", "active"},
			"rows": []any{
				[]any{"Alice", "alice@example.com", true},
				[]any{"Bob", "bob@example.com", false},
			},
		},
	}

	file, err := generate(context.Background(), strategy, req)
	require.NoError(t, err)
	require.NotNil(t, file)

	assert.Equal(t, "table_export.csv", file.FileName)
	assert.Equal(t, "text/csv; charset=utf-8", file.ContentType)
	assert.Equal(
		t,
		"name,email,active\nAlice,alice@example.com,true\nBob,bob@example.com,false\n",
		string(file.Data),
	)
}

func TestGenerateTable_CustomDelimiterAndFileName(t *testing.T) {
	strategy := NewTableStrategy()

	req := export.Request{
		FileName:   "users_export",
		Format:     export.FormatCSV,
		SourceType: export.SourceTable,
		Delimiter:  ";",
		Payload: map[string]any{
			"columns": []any{"name", "score"},
			"rows": []any{
				[]any{"Alice", 9.5},
				[]any{"Bob", 8.0},
			},
		},
	}

	file, err := generate(context.Background(), strategy, req)
	require.NoError(t, err)

	assert.Equal(t, "users_export.csv", file.FileName)
	assert.Equal(t, "name;score\nAlice;9.5\nBob;8\n", string(file.Data))
}

func TestGenerateTable_InvalidColumns(t *testing.T) {
	strategy := NewTableStrategy()

	req := export.Request{
		Format:     export.FormatCSV,
		SourceType: export.SourceTable,
		Payload: map[string]any{
			"columns": []any{"name", ""},
			"rows": []any{
				[]any{"Alice", "alice@example.com"},
			},
		},
	}

	_, err := generate(context.Background(), strategy, req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidTablePayload))
}

func TestGenerateTable_InvalidRowLength(t *testing.T) {
	strategy := NewTableStrategy()

	req := export.Request{
		Format:     export.FormatCSV,
		SourceType: export.SourceTable,
		Payload: map[string]any{
			"columns": []any{"name", "email"},
			"rows": []any{
				[]any{"Alice"},
			},
		},
	}

	_, err := generate(context.Background(), strategy, req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidTablePayload))
}

func TestGenerateTable_ContextCancelled(t *testing.T) {
	strategy := NewTableStrategy()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := export.Request{
		Format:     export.FormatCSV,
		SourceType: export.SourceTable,
		Payload: map[string]any{
			"columns": []any{"name"},
			"rows": []any{
				[]any{"Alice"},
			},
		},
	}

	_, err := generate(ctx, strategy, req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled))
}
