package repository

import (
	"bytes"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestListTraceIDsReturnsDistinctTraceIDs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT trace_id FROM replay_sessions ORDER BY trace_id")).
		WillReturnRows(sqlmock.NewRows([]string{"trace_id"}).
			AddRow("trace-123").
			AddRow("trace-456"))

	traceIDs, err := NewReplayRepository(db).ListTraceIDs()
	if err != nil {
		t.Fatal(err)
	}
	if len(traceIDs) != 2 || traceIDs[0] != "trace-123" || traceIDs[1] != "trace-456" {
		t.Fatalf("unexpected trace IDs: %#v", traceIDs)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestListTraceIDsReturnsEmptyList(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT trace_id FROM replay_sessions ORDER BY trace_id")).
		WillReturnRows(sqlmock.NewRows([]string{"trace_id"}))

	traceIDs, err := NewReplayRepository(db).ListTraceIDs()
	if err != nil {
		t.Fatal(err)
	}
	if traceIDs == nil || len(traceIDs) != 0 {
		t.Fatalf("expected an empty non-nil list, got %#v", traceIDs)
	}
}

func TestListTraceIDsLogsSuccessAndFailure(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	defer slog.SetDefault(previous)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	query := regexp.QuoteMeta("SELECT DISTINCT trace_id FROM replay_sessions ORDER BY trace_id")
	mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"trace_id"}).AddRow("trace-123"))
	if _, err := NewReplayRepository(db).ListTraceIDs(); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(query).WillReturnError(errors.New("database unavailable"))
	if _, err := NewReplayRepository(db).ListTraceIDs(); err == nil {
		t.Fatal("expected database error")
	}

	logOutput := output.String()
	if !strings.Contains(logOutput, "method=ListTraceIDs") || !strings.Contains(logOutput, "status=succeeded") || !strings.Contains(logOutput, "status=failed") {
		t.Fatalf("expected repository lifecycle logs, got %s", logOutput)
	}
}
