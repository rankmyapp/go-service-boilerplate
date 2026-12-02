package main

import (
	"github.com/rankmyapp/go-service-boilerplate/internal/export"
	"github.com/rankmyapp/go-service-boilerplate/internal/export/csv"
	"github.com/rankmyapp/go-service-boilerplate/internal/export/jpeg"
	"github.com/rankmyapp/go-service-boilerplate/internal/export/pdf"
)

// Module "example-export".

type exportsConfig = export.Config

func registerExports(d deps) error {
	svc := export.NewService(map[export.Key]export.Strategy{
		{Format: export.FormatCSV, Source: export.SourceTable}:  csv.NewTableStrategy(),
		{Format: export.FormatCSV, Source: export.SourceChart}:  csv.NewChartStrategy(),
		{Format: export.FormatPDF, Source: export.SourceTable}:  pdf.NewTableStrategy(),
		{Format: export.FormatJPEG, Source: export.SourceChart}: jpeg.NewChartStrategy(),
	})
	return export.Register(d.API, svc, d.Auth, d.Cfg.Exports.Permissions)
}
