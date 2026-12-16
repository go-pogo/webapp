// Copyright (c) 2024, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package logger

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/ansel1/console-slog"
	"github.com/go-logr/logr"
	"github.com/go-pogo/buildinfo"
	"github.com/go-pogo/healthcheck"
	"github.com/go-pogo/healthcheck/healthclient"
	"github.com/go-pogo/serv"
	"github.com/go-pogo/serv/accesslog"
	"go.opentelemetry.io/otel"
)

type BuildInfoLogger interface {
	LogBuildInfo(bld *buildinfo.BuildInfo)
	LogBuildInfoModules(bld *buildinfo.BuildInfo, modules ...string)
}

type RegisterRouteLogger interface {
	LogRegisterRoute(route serv.Route)
}

type OTELLoggerSetter interface {
	SetOTELLogger()
}

type Config struct {
	Level         slog.Level `env:"LOG_LEVEL" default:"warn" description:"Valid levels are: debug, info, warn, error, fatal, panic"`
	WithTimestamp bool       `env:"LOG_TIMESTAMP" default:"true" description:"Starts the log's line with a timestamp when true"`
}

var (
	_ BuildInfoLogger     = (*Logger)(nil)
	_ RegisterRouteLogger = (*Logger)(nil)
	_ OTELLoggerSetter    = (*Logger)(nil)

	_ serv.Logger         = (*Logger)(nil)
	_ accesslog.Logger    = (*Logger)(nil)
	_ healthcheck.Logger  = (*Logger)(nil)
	_ healthclient.Logger = (*Logger)(nil)
)

// use aliases te resolve type naming conflicts
// when embedding these in Logger
type servLogger = serv.Logger
type accesslogLogger = accesslog.Logger
type healthcheckLogger = healthcheck.Logger
type healthclientLogger = healthclient.Logger

// Logger uses [slog.Logger] and implements several logging interfaces.
type Logger struct {
	*slog.Logger

	servLogger
	accesslogLogger
	healthcheckLogger
	healthclientLogger
}

// NewProductionLogger returns a production ready [Logger].
func NewProductionLogger(conf Config) *Logger {
	return newLogger(conf, slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: conf.Level,
	}))
}

// NewDevelopmentLogger returns a [Logger] configured for development
// environments.
func NewDevelopmentLogger(conf Config) *Logger {
	return newLogger(conf, console.NewHandler(os.Stdout, &console.HandlerOptions{
		Level:      conf.Level,
		TimeFormat: time.StampMilli,
	}))
}

func newLogger(conf Config, handler slog.Handler) *Logger {
	if !conf.WithTimestamp {
		handler = &noTime{handler}
	}

	logger := slog.New(handler)
	return &Logger{
		Logger:             logger,
		servLogger:         serv.NewLogger(logger),
		accesslogLogger:    accesslog.NewLogger(logger),
		healthcheckLogger:  healthcheck.NewLogger(logger),
		healthclientLogger: healthclient.NewLogger(logger),
	}
}

// LogBuildInfo is part of the [BuildInfoLogger] interface.
func (l *Logger) LogBuildInfo(bld *buildinfo.BuildInfo) {
	if bld == nil {
		return
	}

	l.LogAttrs(context.Background(), slog.LevelInfo, "buildinfo", bld.LogValue().Group()...)
}

// LogBuildInfoModules is part of the [BuildInfoLogger] interface.
func (l *Logger) LogBuildInfoModules(bld *buildinfo.BuildInfo, modules ...string) {
	if bld == nil {
		return
	}

	for _, name := range modules {
		if mod := bld.Module(name); mod != nil {
			l.Info("module",
				slog.String("path", mod.Path),
				slog.String("version", mod.Version),
				slog.String("checksum", mod.Sum),
			)
		}
	}
}

// LogRegisterRoute is part of the [RegisterRouteLogger] interface.
func (l *Logger) LogRegisterRoute(route serv.Route) {
	l.Debug("register route",
		slog.String("name", route.Name),
		slog.String("method", route.Method),
		slog.String("pattern", route.Pattern),
	)
}

// SetOTELLogger is part of the [OTELLoggerSetter] interface.
func (l *Logger) SetOTELLogger() {
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		l.Error("otel error", slog.Any("error", err))
	}))

	otel.SetLogger(logr.FromSlogHandler(l.Handler()))
}
