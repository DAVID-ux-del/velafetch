package api

import (
	"github.com/DAVID-ux-del/velafetch/apps/core/internal/api/handler"
	"github.com/DAVID-ux-del/velafetch/apps/core/internal/api/server"
	"github.com/DAVID-ux-del/velafetch/apps/core/internal/core"
	"github.com/DAVID-ux-del/velafetch/apps/core/internal/db"
	"github.com/DAVID-ux-del/velafetch/apps/core/internal/tasklog"
)

// ServerOptions re-exports server.Options for external use.
type ServerOptions = server.Options

// NewServer creates an HTTP server instance.
// database may be nil, in which case only queue management is provided without database persistence.
func NewServer(queue *core.TaskQueue, logs *tasklog.Manager, database *db.Database, confStore handler.ConfigStore, opts ...ServerOptions) *server.Server {
	return server.New(queue, logs, database, confStore, opts...)
}
