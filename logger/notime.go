// Copyright (c) 2026, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package logger

import (
	"context"
	"log/slog"
	"time"
)

var _ slog.Handler = (*noTime)(nil)

type noTime struct {
	slog.Handler
}

func (nt *noTime) Handle(ctx context.Context, record slog.Record) error {
	record.Time = time.Time{}
	return nt.Handler.Handle(ctx, record)
}
