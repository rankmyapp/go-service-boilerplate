package export

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/apperr"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/config"
)

type fakeStrategy struct{ err error }

func (f fakeStrategy) Prepare(req Request) (*File, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &File{
		Name:        req.FileName + ".csv",
		ContentType: "text/csv; charset=utf-8",
		Write: func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "a,b\n1,2\n")
			return err
		},
	}, nil
}

func newAPI(t *testing.T, strategies map[Key]Strategy) humatest.TestAPI {
	t.Helper()
	_, api := humatest.New(t)
	az, err := auth.New(auth.Config{Enabled: false}, config.EnvLocal, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	api.UseMiddleware(az.Middleware(api))
	require.NoError(t, Register(api, NewService(strategies), az, Permissions{}))
	return api
}

func TestCreate_StreamsFileWithHeaders(t *testing.T) {
	api := newAPI(t, map[Key]Strategy{{FormatCSV, SourceTable}: fakeStrategy{}})
	resp := api.Post("/exports", map[string]any{
		"format": "csv", "source_type": "table", "file_name": "report", "payload": map[string]any{},
	})
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Equal(t, "text/csv; charset=utf-8", resp.Header().Get("Content-Type"))
	assert.Equal(t, `attachment; filename="report.csv"`, resp.Header().Get("Content-Disposition"))
	assert.Equal(t, "a,b\n1,2\n", resp.Body.String())
}

func TestCreate_UnsupportedIs422(t *testing.T) {
	api := newAPI(t, map[Key]Strategy{})
	resp := api.Post("/exports", map[string]any{"format": "pdf", "source_type": "chart", "payload": map[string]any{}})
	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	assert.Contains(t, resp.Body.String(), "unsupported")
}

func TestCreate_InvalidPayloadIs422BeforeBody(t *testing.T) {
	bad := apperr.New(apperr.KindInvalid, "invalid table payload")
	api := newAPI(t, map[Key]Strategy{{FormatCSV, SourceTable}: fakeStrategy{err: bad}})
	resp := api.Post("/exports", map[string]any{"format": "csv", "source_type": "table", "payload": map[string]any{}})
	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	assert.Empty(t, resp.Header().Get("Content-Disposition"))
}

func TestSafeFileName(t *testing.T) {
	assert.Equal(t, "passwd", SafeFileName("../../etc/passwd"))
	assert.Equal(t, "a_b_.csv", SafeFileName(`a"b;.csv`))
	assert.Equal(t, "export", SafeFileName("..."))
	assert.NotContains(t, SafeFileName(`..\..\x`), `\`)
}

func TestDemoEvents_SendsProgressThenDone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var got []any
		err := streamDemo(t.Context(), func(v any) error { got = append(got, v); return nil }, 3, time.Second)
		require.NoError(t, err)
		require.Len(t, got, 4)
		assert.Equal(t, ProgressEvent{Percent: 100}, got[2])
		assert.Equal(t, DoneEvent{}, got[3])
	})
}

func TestDemoEvents_StopsWhenClientLeaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		sent := 0
		done := make(chan error, 1)
		go func() {
			done <- streamDemo(ctx, func(any) error {
				sent++
				if sent == 2 {
					cancel()
				}
				return nil
			}, 10, time.Second)
		}()
		synctest.Wait()
		err := <-done
		assert.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, 2, sent)
	})
}

func TestDemoEvents_StopsOnSendError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		boom := errors.New("client gone")
		err := streamDemo(t.Context(), func(any) error { return boom }, 10, time.Second)
		assert.ErrorIs(t, err, boom)
	})
}

func TestDemoEvents_Route(t *testing.T) {
	api := newAPI(t, map[Key]Strategy{})
	resp := api.Get("/exports/demo-events?steps=2")
	assert.Equal(t, http.StatusOK, resp.Code)
	body := resp.Body.String()
	assert.Equal(t, 2, strings.Count(body, "event: progress"))
	assert.Contains(t, body, "event: done")
}
