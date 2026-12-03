package enginetest_test

import (
	"testing"

	"github.com/dolthub/go-mysql-server/enginetest"
	"github.com/dolthub/go-mysql-server/enginetest/queries"
	"github.com/dolthub/go-mysql-server/sql"
)

func TestDolt12722WindowAliasInHaving(t *testing.T) {
	script := queries.ScriptTest{
		Name: "HAVING resolves aliases by ownership and rejects window results",
		SetUpScript: []string{
			"CREATE TABLE window_having_test (pk INT PRIMARY KEY, v INT)",
			"INSERT INTO window_having_test VALUES (1, 10),(2, 20),(3, 30),(4, 40),(5, 50)",
		},
		Assertions: []queries.ScriptTestAssertion{
			{
				Query:       "SELECT pk, ROW_NUMBER() OVER (ORDER BY pk) AS rn FROM window_having_test HAVING rn > 3",
				ExpectedErr: sql.ErrWindowAliasInHaving,
			},
			{
				Query:       "SELECT pk, ROW_NUMBER() OVER (ORDER BY pk) + 1 AS rn FROM window_having_test HAVING rn > 3",
				ExpectedErr: sql.ErrWindowAliasInHaving,
			},
			{
				Query:       "SELECT pk, ROW_NUMBER() OVER (ORDER BY pk) AS rn FROM window_having_test HAVING (SELECT rn) > 3",
				ExpectedErr: sql.ErrWindowAliasInHaving,
			},
			{
				Query:       "SELECT pk, COUNT(*) AS n, ROW_NUMBER() OVER (ORDER BY pk) AS rn FROM window_having_test GROUP BY pk HAVING rn > 3",
				ExpectedErr: sql.ErrWindowAliasInHaving,
			},
			{
				Query:    "SELECT pk, v + 1 AS adjusted FROM window_having_test HAVING adjusted > 31 ORDER BY pk",
				Expected: []sql.Row{{4, int64(41)}, {5, int64(51)}},
			},
			{
				Query:    "SELECT pk, rn FROM (SELECT pk, ROW_NUMBER() OVER (ORDER BY pk) AS rn FROM window_having_test) d HAVING rn > 3 ORDER BY pk",
				Expected: []sql.Row{{4, int64(4)}, {5, int64(5)}},
			},
		},
	}
	t.Run("ordinary", func(t *testing.T) {
		enginetest.TestScript(t, enginetest.NewDefaultMemoryHarness(), script)
	})
	t.Run("prepared", func(t *testing.T) {
		enginetest.TestScriptPrepared(t, enginetest.NewDefaultMemoryHarness(), script)
	})
}
