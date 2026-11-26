// Exact retained SQL results, metadata, warnings and refusal oracles.
package enginetest_test

import (
	"fmt"
	"github.com/dolthub/go-mysql-server/enginetest"
	"github.com/dolthub/go-mysql-server/enginetest/queries"
	"github.com/dolthub/go-mysql-server/enginetest/setup"
	"testing"
)

func TestForkRetainedControls(t *testing.T) {
	for _, prepared := range []bool{false, true} {
		t.Run(fmt.Sprintf("prepared=%v", prepared), func(t *testing.T) {
			h := enginetest.NewDefaultMemoryHarness()
			h.Setup(setup.SimpleSetup...)
			e := enginetest.MustNewEngine(t, h)
			defer e.Close()
			for _, q := range queries.ForkRetainedFunctionQueryTests {
				if q.Skip || (prepared && q.SkipPrepared) {
					continue
				}
				if prepared {
					enginetest.TestPreparedQueryWithEngine(t, h, e, q)
				} else {
					enginetest.TestQuery(t, h, e, q)
				}
			}
			for _, s := range queries.ForkRetainedNumericScriptTests {
				h := enginetest.NewDefaultMemoryHarness()
				if prepared {
					enginetest.TestScriptPrepared(t, h, s)
				} else {
					enginetest.TestScript(t, h, s)
				}
			}
			for _, s := range queries.ForkRetainedProcedureLogicTests {
				h := enginetest.NewDefaultMemoryHarness()
				if prepared {
					enginetest.TestScriptPrepared(t, h, s)
				} else {
					enginetest.TestScript(t, h, s)
				}
			}
			for _, s := range queries.ForkRetainedTemporalScriptTests {
				h := enginetest.NewDefaultMemoryHarness()
				if prepared {
					enginetest.TestScriptPrepared(t, h, s)
				} else {
					enginetest.TestScript(t, h, s)
				}
			}
		})
	}
}
