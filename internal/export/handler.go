package export

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/sse"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/apperr"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
)

// Config holds the per-route legacy (v1) permission ids.
type Config struct {
	Permissions Permissions `envPrefix:"AUTH_V1_PERMISSIONS_EXPORTS_"`
}

// Permissions lists the v1 permission ids accepted by each route.
type Permissions struct {
	Create []int `env:"CREATE"`
	Events []int `env:"EVENTS"`
}

type createInput struct {
	Body Request
}

type eventsInput struct {
	Steps int `query:"steps" minimum:"1" maximum:"20" default:"10" doc:"Number of progress events"`
}

// Register adds the export routes to api.
func Register(api huma.API, svc *Service, az *auth.Authorizer, p Permissions) error {
	create := huma.Operation{
		OperationID: "create-export", Method: http.MethodPost, Path: "/exports",
		Summary: "Export data as a file (streamed)", Tags: []string{"exports"},
		Responses: map[string]*huma.Response{
			"200": {Description: "The file", Content: map[string]*huma.MediaType{
				"text/csv": {}, "application/pdf": {}, "image/jpeg": {},
			}},
		},
	}
	if err := az.Protect(&create, p.Create); err != nil {
		return err
	}
	huma.Register(api, create, func(ctx context.Context, in *createInput) (*huma.StreamResponse, error) {
		f, err := svc.Prepare(in.Body)
		if err != nil {
			return nil, apperr.ToHuma(ctx, err)
		}
		return &huma.StreamResponse{Body: func(hctx huma.Context) {
			hctx.SetHeader("Content-Type", f.ContentType)
			hctx.SetHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, f.Name))
			hctx.SetStatus(http.StatusOK)
			if err := f.Write(hctx.Context(), hctx.BodyWriter()); err != nil {
				// Headers are gone already: the client sees a truncated file.
				slog.WarnContext(hctx.Context(), "export stream stopped", "error", err)
			}
		}}, nil
	})

	events := huma.Operation{
		OperationID: "export-demo-events", Method: http.MethodGet, Path: "/exports/demo-events",
		Summary: "Server-Sent Events demo (simulated progress)", Tags: []string{"exports"},
	}
	if err := az.Protect(&events, p.Events); err != nil {
		return err
	}
	// sse.Register flushes each event and refreshes the write deadline itself.
	sse.Register(api, events, map[string]any{
		"progress": ProgressEvent{},
		"done":     DoneEvent{},
	}, func(ctx context.Context, in *eventsInput, send sse.Sender) {
		if err := streamDemo(ctx, send.Data, in.Steps, demoInterval); err != nil {
			slog.DebugContext(ctx, "sse demo stopped", "error", err)
		}
	})
	return nil
}
