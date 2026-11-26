// Retained unexpected-error controls; activated after the reviewed catalog helper implementation.
package information_schema

import (
	"context"
	"github.com/dolthub/go-mysql-server/sql"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCatalogEnumerationPreservesUnexpectedErrors(t *testing.T) {
	ctx := sql.NewContext(context.Background())
	failure := sql.ErrInvalidType.New("metadata sentinel")
	tableDB := tableMetadataFailure{failure: failure}
	checks := map[string]func() error{
		"table_iteration":  func() error { return iterDBTables(ctx, tableDB, func(sql.Table) (bool, error) { return true, nil }) },
		"table_resolution": func() error { return forEachDBTable(ctx, nil, tableDB, func(sql.Table) error { return nil }) },
		"views":            func() error { _, err := dbViews(ctx, viewMetadataFailure{failure: failure}); return err },
		"triggers":         func() error { _, err := dbTriggers(ctx, triggerMetadataFailure{failure: failure}); return err },
		"events":           func() error { _, err := dbEvents(ctx, eventMetadataFailure{failure: failure}); return err },
	}
	for name, check := range checks {
		t.Run(name, func(t *testing.T) { err := check(); require.Error(t, err); require.True(t, sql.ErrInvalidType.Is(err)) })
	}
}
