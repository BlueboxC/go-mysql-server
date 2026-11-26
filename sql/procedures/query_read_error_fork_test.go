// Copyright 2026 BlueboxC
// Licensed under the Apache License, Version 2.0.
package procedures

import (
	"context"
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/dolthub/go-mysql-server/sql"
	"github.com/dolthub/go-mysql-server/sql/types"
	ast "github.com/dolthub/vitess/go/vt/sqlparser"
)

type forkQueryReadErrorIter struct {
	rows     []sql.Row
	nextErr  error
	closeErr error
	next     int
	closed   int
}

func (i *forkQueryReadErrorIter) Next(*sql.Context) (sql.Row, error) {
	i.next++
	if i.next <= len(i.rows) {
		return i.rows[i.next-1], nil
	}
	if i.nextErr != nil {
		return nil, i.nextErr
	}
	return nil, io.EOF
}

func (i *forkQueryReadErrorIter) Close(*sql.Context) error {
	i.closed++
	return i.closeErr
}

type forkQueryReadErrorRunner struct {
	iter   sql.RowIter
	schema sql.Schema
	calls  int
}

var _ sql.StatementRunner = (*forkQueryReadErrorRunner)(nil)

func (r *forkQueryReadErrorRunner) QueryWithBindings(_ *sql.Context, _ string, _ ast.Statement, _ map[string]ast.Expr, _ *sql.QueryFlags) (sql.Schema, sql.RowIter, *sql.QueryFlags, error) {
	r.calls++
	return r.schema, r.iter, nil, nil
}

func TestForkQueryPreservesReadError(t *testing.T) {
	readErr := errors.New("original Next failure")
	closeErr := errors.New("secondary Close failure")
	cases := []struct {
		name     string
		nextErr  error
		closeErr error
		wantErr  error
	}{
		{"read_and_close_fail", readErr, closeErr, readErr},
		{"read_only_fails", readErr, nil, readErr},
		{"close_only_fails", nil, closeErr, closeErr},
		{"success_then_eof", nil, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := sql.NewContext(context.Background())
			rows := []sql.Row{{int64(17)}}
			iter := &forkQueryReadErrorIter{rows: rows, nextErr: tc.nextErr, closeErr: tc.closeErr}
			wantSchema := sql.Schema{{Name: "value", Type: types.Int64}}
			runner := &forkQueryReadErrorRunner{iter: iter, schema: wantSchema}
			gotSchema, gotRows, err := query(ctx, runner, &ast.Select{})
			if err != tc.wantErr {
				t.Fatalf("query returned %v, want original error identity %v", err, tc.wantErr)
			}
			if iter.closed != 1 {
				t.Fatalf("underlying iterator closed %d times, want once", iter.closed)
			}
			if iter.next != 2 || runner.calls != 1 {
				t.Fatalf("drain/runner counts Next=%d query=%d, want 2/1", iter.next, runner.calls)
			}
			if tc.wantErr != nil {
				if gotSchema != nil || gotRows != nil {
					t.Fatal("failed query returned a partial materialized result")
				}
				return
			}
			if !reflect.DeepEqual(gotSchema, wantSchema) {
				t.Fatalf("schema changed: %#v", gotSchema)
			}
			row, err := gotRows.Next(ctx)
			if err != nil || !reflect.DeepEqual(row, rows[0]) {
				t.Fatalf("materialized row=%#v err=%v", row, err)
			}
			if _, err := gotRows.Next(ctx); err != io.EOF {
				t.Fatalf("materialized EOF=%v", err)
			}
			if err := gotRows.Close(ctx); err != nil || iter.closed != 1 {
				t.Fatalf("wrapper Close=%v; underlying close count=%d", err, iter.closed)
			}
		})
	}
}
