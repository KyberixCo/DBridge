package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"oramcp/backend/audit"
	"oramcp/backend/mcp"
	"oramcp/backend/models"
)

var errTraceUnavailable = errors.New("MCP trace storage is unavailable")

func attachTraces(server *mcp.MCPServer, dir string) (*audit.TraceStore, error) {
	// Never revert to legacy MCP payload logging when the managed store fails.
	server.SetTraceRecorder(func(models.TraceEntry) error { return errTraceUnavailable })
	store, err := audit.OpenTraceStore(dir)
	if err != nil {
		return nil, err
	}
	server.SetTraceRecorder(store.RecordTrace)
	return store, nil
}

func maintainTraces(ctx context.Context, store *audit.TraceStore) {
	prune := func() {
		if err := store.Prune(); err != nil {
			fmt.Fprintln(os.Stderr, "dbridge: could not prune MCP traces:", err)
		}
	}
	prune()
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			prune()
		}
	}
}

func (a *App) ListTraces(filter models.TraceFilter) ([]models.TraceEntry, error) {
	if a.traces == nil {
		return nil, errTraceUnavailable
	}
	return a.traces.List(filter)
}

func (a *App) GetTrace(id int64) (models.TraceEntry, error) {
	if a.traces == nil {
		return models.TraceEntry{}, errTraceUnavailable
	}
	return a.traces.Detail(id)
}

func (a *App) GetTraceRetention() (int, error) {
	if a.traces == nil {
		return 0, errTraceUnavailable
	}
	return a.traces.RetentionDays()
}

func (a *App) SetTraceRetention(days int) error {
	if a.traces == nil {
		return errTraceUnavailable
	}
	return a.traces.SetRetentionDays(days)
}

// ListSessionCompliance returns the session-start compliance derived from MCP
// traces. When project is non-empty, only sessions that touched that project
// name are returned.
func (a *App) ListSessionCompliance(project string) ([]models.SessionCompliance, error) {
	if a.traces == nil {
		return nil, errTraceUnavailable
	}
	return a.traces.ListSessionCompliance(project)
}

func (a *App) VerifyTraces() (models.AuditVerification, error) {
	if a.traces == nil {
		return models.AuditVerification{}, errTraceUnavailable
	}
	return a.traces.Verify()
}
