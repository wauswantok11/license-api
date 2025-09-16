package repositories

import (
	// "git.inet.co.th/moph/go-health-id/app"
	// "git.inet.co.th/moph/go-health-id/config"
	// "git.inet.co.th/moph/go-health-id/pkg/requests"

	"license-api/app"
	"license-api/config"
	"license-api/pkg/database"
)

const moduleName = "frontweb"

type Repository struct {
	app    *app.Context
	dbMain *database.Client
	// http *requests.HttpClient
	// log    *logrus.Entry
	// tracer trace.Tracer
}

func (r Repository) Module() string {
	return moduleName
}

func (r Repository) AppCfg() *config.Config {
	return r.app.Config
}

// func (r Repository) Log() *logrus.Entry {
// 	return r.log.Dup()
// }

// func (r Repository) Trace(ctx context.Context, spanName string, attributes ...trace.SpanStartOption) (context.Context, trace.Span) {
// 	return r.tracer.Start(ctx, spanName, attributes...)
// }

func New(app *app.Context) (*Repository, error) {
	// l := app.NewLogger().WithField("module", moduleName)
	// httpClient := requests.NewHttpClient(app.AddSyslogHook(l, moduleName))
	dbMain, err := app.NewDBMainClient()
	if err != nil {
		return nil, err
	}
	return &Repository{
		app:    app,
		dbMain: dbMain,
		// http: httpClient,
		// log:    l,
		// tracer: otel.Tracer(moduleName),
	}, nil
}
