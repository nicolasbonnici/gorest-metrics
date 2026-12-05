package metrics

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest-metrics/migrations"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/plugin"
)

const modulePath = "github.com/nicolasbonnici/gorest-metrics"

var (
	_ plugin.Plugin            = (*MetricsPlugin)(nil)
	_ plugin.EndpointSetup     = (*MetricsPlugin)(nil)
	_ plugin.Closer            = (*MetricsPlugin)(nil)
	_ plugin.ManifestProvider  = (*MetricsPlugin)(nil)
	_ plugin.MigrationProvider = (*MetricsPlugin)(nil)
	_ plugin.OpenAPIProvider   = (*MetricsPlugin)(nil)
)

type MetricsPlugin struct {
	config Config
	db     database.Database
	writer *batchWriter
}

func NewPlugin() plugin.Plugin {
	return &MetricsPlugin{}
}

func (p *MetricsPlugin) Name() string {
	return "metrics"
}

func (p *MetricsPlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Version: plugin.ModuleVersion(modulePath),
		GoREST:  ">=0.8.0 <0.9.0",
		WriteRoutes: []plugin.Route{
			{Method: fiber.MethodPost, Path: "/metrics"},
			{Method: fiber.MethodPut, Path: "/metrics/:id"},
			{Method: fiber.MethodDelete, Path: "/metrics/:id"},
		},
	}
}

func (p *MetricsPlugin) Initialize(raw map[string]any) error {
	cfg, env, err := plugin.DecodeConfig[Config](raw)
	if err != nil {
		return err
	}
	cfg.Database = env.DB
	cfg.AuthMiddleware = env.AuthMiddleware()
	p.config, p.db = *cfg, env.DB
	return nil
}

func (p *MetricsPlugin) SetupEndpoints(router fiber.Router) error {
	if p.db == nil {
		return nil
	}

	p.writer = newBatchWriter(p.db, batchWriterOptions{})
	RegisterRoutes(router, p.db, &p.config, p.writer)
	return nil
}

// Close flushes any buffered metrics and stops the background writer.
// gorest.Start calls it through plugin.Closer once the HTTP server has
// drained; before v0.8 nothing did, and a SIGTERM lost the buffer.
func (p *MetricsPlugin) Close(ctx context.Context) error {
	if p.writer == nil {
		return nil
	}
	return p.writer.shutdown(ctx)
}

func (p *MetricsPlugin) MigrationSource() any {
	return migrations.GetMigrations()
}

func (p *MetricsPlugin) MigrationDependencies() []string {
	return []string{}
}

func (p *MetricsPlugin) GetOpenAPIResources() []plugin.OpenAPIResource {
	return []plugin.OpenAPIResource{{
		Name:          "metric",
		PluralName:    "metrics",
		BasePath:      "/metrics",
		Tags:          []string{"Metrics"},
		ResponseModel: MetricResponseDTO{},
		CreateModel:   MetricCreateDTO{},
		UpdateModel:   MetricUpdateDTO{},
		Description:   "Integer metrics tracking for polymorphic resources",
	}}
}
