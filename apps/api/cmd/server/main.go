package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	sentryotel "github.com/getsentry/sentry-go/otel"
	sentryotlp "github.com/getsentry/sentry-go/otel/otlp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/charmbracelet/log"

	_ "corgimoney.com/ent/runtime"
	"corgimoney.com/gql"
	"github.com/go-chi/httprate"

	"corgimoney.com/cmd/server/auth"
	"corgimoney.com/cmd/server/config"
	"corgimoney.com/cmd/server/database"
	"corgimoney.com/ent"
	"corgimoney.com/ent/user"
	"corgimoney.com/ent/userkey"
	"corgimoney.com/internal/contextkeys"
	"corgimoney.com/internal/frankfurter"
	"corgimoney.com/internal/ledger"
	"corgimoney.com/internal/market/crypto"
	"corgimoney.com/internal/market/stock"
	"corgimoney.com/internal/mcpserver"
	"corgimoney.com/internal/seed"
	"entgo.io/contrib/entgql"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/markbates/goth/gothic"
)

func provisionUser(ctx context.Context, client *ent.Client, email, name, providerUserID, provider string) (int, error) {
	// Create/update user
	userID, err := client.User.Create().
		SetEmail(email).
		SetName(name).
		OnConflict(entsql.ConflictColumns(user.FieldEmail)).
		Ignore().ID(contextkeys.NewPrivacyBypassContext(ctx))
	if err != nil {
		return 0, fmt.Errorf("failed creating user: %w", err)
	}

	// Create/update user key
	err = client.UserKey.Create().
		SetUserID(userID).
		SetKey(providerUserID).
		SetProvider(userkey.Provider(provider)).
		OnConflict(entsql.ConflictColumns(userkey.FieldProvider, userkey.FieldKey)).
		Ignore().Exec(contextkeys.NewPrivacyBypassContext(ctx))
	if err != nil {
		return 0, fmt.Errorf("failed creating user key: %w", err)
	}

	return userID, nil
}

func main() {
	ctx := context.Background()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	// Setup logging
	logger := setupLogging(cfg.IsProd)

	// To initialize Sentry's handler, you need to initialize Sentry itself beforehand
	if err := sentry.Init(sentry.ClientOptions{
		Dsn: cfg.SentryDSN,
		// Set TracesSampleRate to 1.0 to capture 100%
		// of transactions for tracing.
		// We recommend adjusting this value in production,
		EnableTracing:    true,
		TracesSampleRate: 1.0,
		DataCollection:   &sentry.DataCollection{},
		Integrations: func(integrations []sentry.Integration) []sentry.Integration {
			return append(integrations, sentryotel.NewOtelIntegration())
		},
	}); err != nil {
		logger.Error("Sentry initialization failed", "err", err)
	}
	defer sentry.Flush(time.Second)

	var traceOptions []sdktrace.TracerProviderOption
	if cfg.SentryDSN != "" {
		exporter, err := sentryotlp.NewTraceExporter(ctx, cfg.SentryDSN)
		if err != nil {
			logger.Error("Sentry trace exporter initialization failed", "err", err)
		} else {
			traceOptions = append(traceOptions, sdktrace.WithBatcher(exporter))
		}
	}
	tp := sdktrace.NewTracerProvider(traceOptions...)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			logger.Error("Trace provider shutdown failed", "err", err)
		}
	}()
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	meter := sentry.NewMeter(context.Background())

	sentryMiddleware := sentryhttp.New(sentryhttp.Options{
		Repanic: true,
	})

	auth.SetupGoth(cfg)

	// Connect database
	entClient, db, err := database.Connect(cfg.PostgresURL)
	if err != nil {
		panic(err)
	}
	defer entClient.Close() //nolint:errcheck
	defer db.Close()        //nolint:errcheck

	// Run migrations
	if err := database.Migrate(db, logger); err != nil {
		panic(err)
	}

	sessionManager := auth.NewSessionManager(db, cfg.IsProd)
	sessionHandler := &auth.SessionHandler{Sessions: sessionManager}

	// Setup internal clients
	frankfurterClient, err := frankfurter.NewClientWithResponses(cfg.FrankfurterBaseURL + "/v2")
	if err != nil {
		panic(fmt.Errorf("failed to create frankfurter client: %w", err))
	}

	if err := seed.Setup(ctx, entClient, frankfurterClient, logger); err != nil {
		logger.Error(
			"database setup failed",
			slog.String("error", err.Error()),
		)
		panic(err)
	}

	stockClient := stock.NewClient(stock.NewYahooProvider())
	cryptoClient := crypto.NewClient(crypto.NewCoinbaseProvider())

	if !cfg.IsProd {
		if err := seed.Seed(ctx, entClient, frankfurterClient, stockClient); err != nil {
			panic(err)
		}
	}

	// Setup router
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{cfg.WebURL},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
			auth.CSRFHeader,
			"sentry-trace",
			"X-Household-ID",
			"X-Display-Currency-ID",
			"baggage",
		},
		AllowCredentials: true,
		MaxAge:           300,
		Debug:            false,
	}))

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Compress(5))
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(httprate.LimitBy(100, time.Minute, func(req *http.Request) (string, error) {
		return httprate.CanonicalizeIP(middleware.GetClientIP(req.Context())), nil
	}))
	r.Use(sentryMiddleware.Handle) // must be after Recoverer

	// Setup GQL
	gqlHandler := newGraphQLHandler(
		gql.NewSchema(
			logger,
			entClient,
			frankfurterClient,
			stockClient,
			cryptoClient,
			meter,
			otel.Tracer("corgimoney-server"),
		),
	)
	gqlHandler.Use(entgql.Transactioner{TxOpener: entClient})
	gqlHandler.AroundOperations(gql.ReadOnlyTokenGuard)
	gqlHandler.AroundOperations(gql.WithSnapshotReviewCache)

	r.Group(func(r chi.Router) {
		r.Use(sessionManager.LoadAndSave)
		r.Use(auth.RequireCSRFHeader)
		r.Use(auth.Middleware(sessionManager, entClient))

		r.Handle("/query", gqlHandler)
	})

	// MCP endpoint for AI clients, authenticated by personal access
	// token only (no cookie session, no CSRF header: bearer credentials
	// are not ambient). In prod Caddy strips /api, so this is /api/mcp.
	r.Group(func(r chi.Router) {
		r.Use(auth.PATMiddleware(entClient))

		r.Handle("/mcp", mcpserver.Handler(ledger.New(entClient, otel.Tracer("corgimoney-server"))))
	})

	r.Handle("/", playground.Handler("GraphQL playground", "/query"))

	// Auth routes. Everything runs on the app origin: in prod Caddy
	// proxies /api/auth/* to this server like the rest of /api/*, so the
	// OAuth callback lands same-origin and the session cookie it sets is
	// host-only on the app origin. There is no auth subdomain, no proxy
	// handoff, and no credential in any redirect URL.
	r.Group(func(r chi.Router) {
		r.Use(sessionManager.LoadAndSave)

		r.Get("/auth/{provider}/callback", func(res http.ResponseWriter, req *http.Request) {
			provider := req.PathValue("provider")

			var userID int
			if !cfg.IsProd && provider == "local" {
				// Keep the existing seed identity until its stored email is migrated.
				// Bypass required: dev-only login shortcut runs before any session
				// exists, so there is no UserIDKey/HouseholdIDKey for
				// FilterMeOrCoMember to use.
				userID = entClient.User.Query().
					Where(user.EmailEQ("joey@corgimoney.com")).
					OnlyIDX(contextkeys.NewPrivacyBypassContext(ctx))
			} else {
				gothicUser, err := gothic.CompleteUserAuth(res, req)
				if err != nil {
					fmt.Fprintln(res, err) //nolint:errcheck
					return
				}
				if gothicUser.Provider != "google" {
					fmt.Fprintf(res, "provider %s not supported", gothicUser.Provider) //nolint:errcheck
					return
				}
				if verifiedEmail, ok := gothicUser.RawData["verified_email"].(bool); !ok || !verifiedEmail {
					fmt.Fprintln(res, "email not verified or could not be determined") //nolint:errcheck
					return
				}
				userID, err = provisionUser(ctx, entClient, gothicUser.Email, gothicUser.Name, gothicUser.UserID, string(userkey.ProviderGoogle))
				if err != nil {
					res.WriteHeader(http.StatusInternalServerError)
					logger.Error("failed provisioning user", "error", err)
					return
				}
			}

			if err := auth.Login(sessionManager, req, userID); err != nil {
				res.WriteHeader(http.StatusInternalServerError)
				logger.Error("failed creating session", "error", err)
				return
			}
			http.Redirect(res, req, cfg.WebURL+"/household", http.StatusTemporaryRedirect)
		})

		r.Get("/auth/session", sessionHandler.Session)
		r.With(auth.RequireCSRFHeader).Post("/auth/logout", sessionHandler.Logout)
	})

	r.Get("/auth/{provider}", gothic.BeginAuthHandler)

	// Health check endpoint
	r.Get(
		"/health",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("OK")) //nolint:errcheck
		}),
	)

	// Start server
	http.ListenAndServe(":"+cfg.Port, r) //nolint:errcheck
}

func setupLogging(isProd bool) *slog.Logger {
	logOptions := log.Options{
		ReportCaller:    true,
		ReportTimestamp: true,
	}
	if isProd {
		logOptions.Formatter = log.JSONFormatter
		logOptions.Level = log.InfoLevel
	} else {
		logOptions.TimeFormat = time.Kitchen
		logOptions.Level = log.DebugLevel
	}

	slogHandler := log.NewWithOptions(os.Stderr, logOptions)
	logger := slog.New(slogHandler)
	slog.SetDefault(logger)

	return logger
}
