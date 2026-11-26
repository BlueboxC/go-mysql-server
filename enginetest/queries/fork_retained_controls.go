// Retained authored assertions from the exact qualified fork; normal/prepared runners below.
package queries

import (
	"github.com/dolthub/go-mysql-server/sql"
	"github.com/dolthub/go-mysql-server/sql/plan"
	"github.com/dolthub/go-mysql-server/sql/types"
	"github.com/dolthub/vitess/go/mysql"
	"github.com/dolthub/vitess/go/sqltypes"
	"time"
)

var ForkRetainedFunctionQueryTests = []QueryTest{
	{
		// https://github.com/dolthub/dolt/issues/12124
		Query:    "SELECT -5 MOD 5, 5 MOD 5",
		Expected: []sql.Row{{int64(0), int64(0)}},
	},
	{
		Query: "SELECT MOD(i, 2) from mytable order by i limit 1",
		Expected: []sql.Row{
			{int64(1)},
		},
	},
	{
		Query:    `SELECT GREATEST(1, 2, "3", 4)`,
		Expected: []sql.Row{{"4"}},
	},
	{
		Query:    `SELECT GREATEST(1, 2, "9", "foo999")`,
		Expected: []sql.Row{{"foo999"}},
	},
	{
		Query: `SELECT GREATEST(i, s) FROM mytable`,
		Expected: []sql.Row{
			{"first row"},
			{"second row"},
			{"third row"},
		},
	},
	{
		Query:    `SELECT GREATEST(CAST("1920-02-03 07:41:11" AS DATETIME), CAST("1980-06-22 14:32:56" AS DATETIME))`,
		Expected: []sql.Row{{time.Date(1980, 6, 22, 14, 32, 56, 0, time.UTC)}},
	},
	{
		Query:    `SELECT GREATEST('2020-01-01 00:00:00', CAST('2021-01-01 00:00:00' AS DATETIME))`,
		Expected: []sql.Row{{"2021-01-01 00:00:00"}},
	},
	{
		Query:    `SELECT GREATEST(CAST('2021-01-01 00:00:00' AS DATETIME), '2020-01-01 00:00:00')`,
		Expected: []sql.Row{{"2021-01-01 00:00:00"}},
	},
	{
		Query:    `SELECT GREATEST('2020-01-01 00:00:00', CAST('2021-01-01 00:00:00' AS DATETIME), '2022-06-01')`,
		Expected: []sql.Row{{"2022-06-01 00:00:00"}},
	},
	{
		Query: "select greatest('invalid date', cast('2002-01-01' as date));",
		Expected: []sql.Row{
			{"2002-01-01"},
		},
	},
	{
		Query: "SELECT GREATEST(CAST('12:00:00.123456' AS TIME(6)),CAST('12:00:00.123455' AS TIME(6)));",
		Expected: []sql.Row{
			{types.Timespan(43200123456)},
		},
	},
	{
		// TODO: Invalid datetime increases the precision to MaxDatetimePrecision
		// Tracking issue: https://github.com/dolthub/dolt/issues/11944
		Skip:  true,
		Query: "select greatest('invalid datetime', cast('2002-01-01' as datetime));",
		Expected: []sql.Row{
			{"2002-01-01 00:00:00.000000"},
		},
		ExpectedWarningsCount: 1,
		ExpectedWarning:       mysql.ERTruncatedWrongValue,
	},
	{
		// TODO: MySQL is able to infer precision from string values
		// Tracking issue: https://github.com/dolthub/dolt/issues/11944
		Skip:  true,
		Query: "select greatest('2001-01-01 12:34:56.123456', cast('2002-01-01' as datetime(2)));",
		Expected: []sql.Row{
			{"2002-01-01 00:00:00.000000"},
		},
		ExpectedWarningsCount: 1,
		ExpectedWarning:       mysql.ERTruncatedWrongValue,
	},
	{
		Query: "select greatest('2010.01.01.12.34.56', cast('2002-01-01' as datetime(2)));",
		Expected: []sql.Row{
			{"2010-01-01 12:34:56.00"},
		},
		ExpectedWarningsCount: 1,
		ExpectedWarning:       4096,
	},
	{
		Query: "select greatest(20100102123456, cast('2002-01-01' as datetime(2)));",
		Expected: []sql.Row{
			{"2010-01-02 12:34:56.00"},
		},
	},
	{
		Query:    `SELECT LEAST(1, 2, "3", 4)`,
		Expected: []sql.Row{{"1"}},
	},
	{
		Query:    `SELECT LEAST(1, 2, "9", "foo999")`,
		Expected: []sql.Row{{"1"}},
	},
	{
		Query: `SELECT LEAST(i, s) FROM mytable`,
		Expected: []sql.Row{
			{"1"},
			{"2"},
			{"3"},
		},
	},
	{
		Query:    `SELECT LEAST('2020-01-01 00:00:00', CAST('2021-01-01 00:00:00' AS DATETIME)) AS v`,
		Expected: []sql.Row{{"2020-01-01 00:00:00"}},
		ExpectedColumns: sql.Schema{
			{Name: "v", Type: types.MustCreateString(sqltypes.Text, 19, sql.Collation_Default)},
		},
	},
	{
		Query:    `SELECT LEAST(CAST('2021-01-01 00:00:00' AS DATETIME), '2020-01-01 00:00:00')`,
		Expected: []sql.Row{{"2020-01-01 00:00:00"}},
	},
	{
		Query:    `SELECT LEAST('2020-01-01', CAST('2021-01-01 00:00:00.123' AS DATETIME(3))) AS v`,
		Expected: []sql.Row{{"2020-01-01 00:00:00.000"}},
		ExpectedColumns: sql.Schema{
			{Name: "v", Type: types.MustCreateString(sqltypes.Text, 23, sql.Collation_Default)},
		},
	},
	{
		// MySQL8.4 derives FSP6 from the invalid string; retain both warning checks.
		Query:                 `SELECT LEAST('abc', CAST('2021-01-01 00:00:00' AS DATETIME)), GREATEST(CAST('2021-01-01 00:00:00' AS DATETIME), 'abc')`,
		Expected:              []sql.Row{{"2021-01-01 00:00:00", "2021-01-01 00:00:00.000000"}},
		ExpectedWarning:       mysql.ERTruncatedWrongValue,
		ExpectedWarningsCount: 2,
	},
	{
		Query:    `SELECT LEAST('2020-01-01 00:00:00', CAST('2021-01-01 00:00:00' AS DATETIME), NULL)`,
		Expected: []sql.Row{{nil}},
	},
	{
		Query: `SELECT i, LEAST('2020-01-04 00:00:00', timestamp_col), GREATEST(timestamp_col, '2020-01-04 00:00:00') FROM datetime_table ORDER BY i`,
		Expected: []sql.Row{
			{1, "2020-01-02 12:00:00", "2020-01-04 00:00:00"},
			{2, "2020-01-04 00:00:00", "2020-01-05 12:00:00"},
			{3, "2020-01-04 00:00:00", "2020-01-07 12:00:01"},
		},
	},
	{
		Query: `SELECT i, LEAST(datetime_col, '2020-01-04 00:00:00'), GREATEST('2020-01-04 00:00:00', datetime_col) FROM datetime_table ORDER BY i`,
		Expected: []sql.Row{
			{1, "2020-01-01 12:00:00", "2020-01-04 00:00:00"},
			{2, "2020-01-04 00:00:00", "2020-01-04 12:00:00"},
			{3, "2020-01-04 00:00:00", "2020-01-07 12:00:00"},
		},
	},
	{
		Query: `SELECT i, LEAST('2020-01-04', date_col), GREATEST(date_col, '2020-01-04 10:00:00') FROM datetime_table ORDER BY i`,
		Expected: []sql.Row{
			{1, "2019-12-31", "2020-01-04"},
			{2, "2020-01-03", "2020-01-04"},
			{3, "2020-01-04", "2020-01-07"},
		},
	},
	{
		Query:    `SELECT LEAST(@@back_log,@@auto_increment_offset)`,
		Expected: []sql.Row{{-1}},
	},
}

var ForkRetainedNumericScriptTests = []ScriptTest{
	{
		Name:    "'%' mod operation result in decimal or float",
		Dialect: "mysql", // % operator between types not defined in other dialects
		SetUpScript: []string{
			"create table a (pk int primary key, c1 int, c2 double, c3 decimal(5,3));",
			"insert into a values (1, 1, 1.111, 1.111), (2, 2, 2.111, 2.111);",
		},
		Assertions: []ScriptTestAssertion{
			{
				Query:    "select c1 % 2, c2 % 2, c3 % 2 from a;",
				Expected: []sql.Row{{int64(1), 1.111, "1.111"}, {int64(0), 0.11100000000000021, "0.111"}},
			},
			{
				Query:    "select c1 % 0.5, c2 % 0.5, c3 % 0.5 from a;",
				Expected: []sql.Row{{"0.0", 0.11099999999999999, "0.111"}, {"0.0", 0.11100000000000021, "0.111"}},
			},
			{
				Query:    "select 20 % c1, 20 % c2, 20 % c3 from a;",
				Expected: []sql.Row{{int64(0), 0.002000000000000224, "0.002"}, {int64(0), 1.0009999999999981, "1.001"}},
			},
		},
	},
	{
		Name: "Greatest and least with decimal arguments",
		// TODO: This should work in Doltgres https://github.com/dolthub/doltgresql/issues/2378
		Dialect: "mysql",
		SetUpScript: []string{
			"create table t(a decimal(6, 2), b decimal(8, 5), c decimal(5, 1));",
			"insert into t values (2.75, 8.8, 3.1);",
		},
		Assertions: []ScriptTestAssertion{
			{
				// https://github.com/dolthub/dolt/issues/10562
				// https://github.com/dolthub/dolt/issues/10567
				Query:    "select greatest(a, b, c), least(a, b, c) from t;",
				Expected: []sql.Row{{"8.80000", "2.75000"}},
			},
			{
				Query: `CREATE TABLE decimal_metadata AS
SELECT
    GREATEST(a, b, c) AS g,
    LEAST(a, b, c) AS l
FROM t
WHERE FALSE`,
				Expected: []sql.Row{{types.NewOkResult(0)}},
			},
			{
				Query: `
SELECT
    column_name,
    column_type
FROM information_schema.columns
WHERE table_schema = DATABASE()
  AND table_name = 'decimal_metadata'
ORDER BY ordinal_position`,
				Expected: []sql.Row{
					{"g", "decimal(9,5)"},
					{"l", "decimal(9,5)"},
				},
			},
		},
	},
	{
		Name:    "Greatest and least preserve exact decimal digits",
		Dialect: "mysql",
		SetUpScript: []string{
			"CREATE TABLE exact_values (" +
				"id INT PRIMARY KEY," +
				"a DECIMAL(31, 30)," +
				"b DECIMAL(31, 30));",
			"INSERT INTO exact_values VALUES" +
				"(1, ' 1.000000000000000000000000000002', ' 1.000000000000000000000000000001')," +
				"(2, '-1.000000000000000000000000000002', '-1.000000000000000000000000000001')," +
				"(3,  NULL,                               ' 1.000000000000000000000000000001')," +
				"(4, '1.000000000000000000000000000002',   NULL);",
		},
		Assertions: []ScriptTestAssertion{
			{
				Query: "SELECT id, GREATEST(a, b) FROM exact_values ORDER BY id;",
				Expected: []sql.Row{
					{1, "1.000000000000000000000000000002"},
					{2, "-1.000000000000000000000000000001"},
					{3, nil},
					{4, nil},
				},
			},
			{
				Query: "SELECT id, GREATEST(b, a) FROM exact_values ORDER BY id;",
				Expected: []sql.Row{
					{1, "1.000000000000000000000000000002"},
					{2, "-1.000000000000000000000000000001"},
					{3, nil},
					{4, nil},
				},
			},
			{
				Query: "SELECT id, LEAST(a, b) FROM exact_values ORDER BY id;",
				Expected: []sql.Row{
					{1, "1.000000000000000000000000000001"},
					{2, "-1.000000000000000000000000000002"},
					{3, nil},
					{4, nil},
				},
			},
			{
				Query: "SELECT id, LEAST(b, a) FROM exact_values ORDER BY id;",
				Expected: []sql.Row{
					{1, "1.000000000000000000000000000001"},
					{2, "-1.000000000000000000000000000002"},
					{3, nil},
					{4, nil},
				},
			},
			{
				Query:    `SELECT GREATEST(CAST(1.25 AS DECIMAL(3, 2)), NULL);`,
				Expected: []sql.Row{{nil}},
			},
			{
				Query:    `SELECT LEAST(NULL, CAST(1.25 AS DECIMAL(3, 2)));`,
				Expected: []sql.Row{{nil}},
			},
			{
				Query: "SELECT GREATEST(" +
					"1.0000000000000000000000000000000000000002," +
					"1.0000000000000000000000000000000000000001);",
				Expected: []sql.Row{
					{"1.0000000000000000000000000000000000000002"},
				},
			},
			{
				Query: "SELECT LEAST(" +
					"1.0000000000000000000000000000000000000002," +
					"1.0000000000000000000000000000000000000001);",
				Expected: []sql.Row{
					{"1.0000000000000000000000000000000000000001"},
				},
			},
			{
				Query: `SELECT GREATEST(1.0, 1.0000000000000000000000000000000000000000);`,
				Expected: []sql.Row{
					{"1.0000000000000000000000000000000000000000"},
				},
			},
			{
				Query: `SELECT LEAST(1.0, 1.0000000000000000000000000000000000000000);`,
				Expected: []sql.Row{
					{"1.0000000000000000000000000000000000000000"},
				},
			},
		},
	},
	{
		Name:    "Greatest and least at the decimal precision limit",
		Dialect: "mysql",
		SetUpScript: []string{
			"CREATE TABLE wide_values (" +
				"id INT PRIMARY KEY," +
				"a DECIMAL(65, 0)," +
				"b DECIMAL(2, 1)," +
				"c DECIMAL(31, 30));",
			"INSERT INTO wide_values VALUES " +
				"(1, '99999999999999999999999999999999999999999999999999999999999999999', 0.1, 0.1)," +
				"(2, '-99999999999999999999999999999999999999999999999999999999999999999', -0.1, -0.1)," +
				"(3, 1, 0.1, 0.1);",
		},
		Assertions: []ScriptTestAssertion{
			{
				Query: `SELECT
    id,
    GREATEST(a, b),
    LEAST(a, b),
    GREATEST(b, a),
    LEAST(b, a)
FROM wide_values
ORDER BY id`,
				Expected: []sql.Row{
					{
						1,
						"99999999999999999999999999999999999999999999999999999999999999999.0",
						"0.1",
						"99999999999999999999999999999999999999999999999999999999999999999.0",
						"0.1",
					},
					{
						2,
						"-0.1",
						"-99999999999999999999999999999999999999999999999999999999999999999.0",
						"-0.1",
						"-99999999999999999999999999999999999999999999999999999999999999999.0",
					},
					{3, "1.0", "0.1", "1.0", "0.1"},
				},
			},
			{
				Query: "SELECT id, GREATEST(a,c), LEAST(a,c) FROM wide_values ORDER BY id",
				Expected: []sql.Row{
					{
						1,
						"99999999999999999999999999999999999999999999999999999999999999999.000000000",
						"0.100000000000000000000000000000",
					},
					{
						2,
						"-0.100000000000000000000000000000",
						"-99999999999999999999999999999999999999999999999999999999999999999.000000000",
					},
					{3, "1.000000000000000000000000000000", "0.100000000000000000000000000000"},
				},
			},
			{
				Query: `CREATE TABLE wide_metadata AS
SELECT
    GREATEST(a, c) AS g,
    LEAST(a, c) AS l
FROM wide_values
WHERE FALSE`,
				Expected: []sql.Row{{types.NewOkResult(0)}},
			},
			{
				Query: `SELECT
    column_name,
    column_type
FROM information_schema.columns
WHERE table_schema = DATABASE()
  AND table_name = 'wide_metadata'
ORDER BY ordinal_position`,
				Expected: []sql.Row{{"g", "decimal(65,30)"}, {"l", "decimal(65,30)"}},
			},
		},
	},
	{
		Name:    "Greatest and least with decimals and integer types",
		Dialect: "mysql",
		SetUpScript: []string{
			`CREATE TABLE mixed_values (
    id INT PRIMARY KEY,
    i BIGINT,
    u BIGINT UNSIGNED,
    d DECIMAL(2, 1),
    f DOUBLE
)`,
			`INSERT INTO mixed_values VALUES
    (1, -9223372036854775808, 18446744073709551615, 0.1, 1.25),
    (2, 9007199254740993, 9007199254740994, 0.1, 1.25),
    (3, 1, 2, NULL, 1.25)`,
		},
		Assertions: []ScriptTestAssertion{
			{
				Query: `SELECT
    id,
    GREATEST(i, u, d),
    LEAST(i, u, d),
    GREATEST(d, u, i),
    LEAST(d, u, i)
FROM mixed_values
ORDER BY id`,
				Expected: []sql.Row{
					{
						1,
						"18446744073709551615.0",
						"-9223372036854775808.0",
						"18446744073709551615.0",
						"-9223372036854775808.0",
					},
					{2, "9007199254740994.0", "0.1", "9007199254740994.0", "0.1"},
					{3, nil, nil, nil, nil},
				},
			},
			{
				Query: "SELECT id, GREATEST(d,f), LEAST(d,f) FROM mixed_values ORDER BY id",
				Expected: []sql.Row{
					{1, float64(1.25), float64(0.1)},
					{2, float64(1.25), float64(0.1)},
					{3, nil, nil},
				},
			},
			{
				Query: `CREATE TABLE mixed_metadata AS
SELECT
    GREATEST(i, d) AS signed_decimal,
    LEAST(u, d) AS unsigned_decimal,
    GREATEST(d, f) AS approximate
FROM mixed_values
WHERE FALSE`,
				Expected: []sql.Row{{types.NewOkResult(0)}},
			},
			{
				Query: `
SELECT
    column_name,
    column_type
FROM information_schema.columns
WHERE table_schema = DATABASE()
  AND table_name = 'mixed_metadata'
ORDER BY ordinal_position`,
				Expected: []sql.Row{
					{"signed_decimal", "decimal(20,1)"},
					{"unsigned_decimal", "decimal(21,1)"},
					{"approximate", "double"},
				},
			},
		},
	},
	{
		Name:    "Greatest and least decimal metadata across integer widths",
		Dialect: "mysql",
		SetUpScript: []string{
			`CREATE TABLE integer_values (
    i8 TINYINT,
    u8 TINYINT UNSIGNED,
    i16 SMALLINT,
    u16 SMALLINT UNSIGNED,
    i24 MEDIUMINT,
    u24 MEDIUMINT UNSIGNED,
    i32 INT,
    u32 INT UNSIGNED,
    i64 BIGINT,
    u64 BIGINT UNSIGNED,
    d DECIMAL(2, 1)
)`,
		},
		Assertions: []ScriptTestAssertion{
			{
				Query: `
CREATE TABLE integer_metadata AS
SELECT
    GREATEST(i8, d) AS i8,
    GREATEST(u8, d) AS u8,
    GREATEST(i16, d) AS i16,
    GREATEST(u16, d) AS u16,
    GREATEST(i24, d) AS i24,
    GREATEST(u24, d) AS u24,
    GREATEST(i32, d) AS i32,
    GREATEST(u32, d) AS u32,
    GREATEST(i64, d) AS i64,
    GREATEST(u64, d) AS u64
FROM integer_values`,
				Expected: []sql.Row{{types.NewOkResult(0)}},
			},
			{
				Query: `
SELECT
    column_name,
    column_type
FROM information_schema.columns
WHERE table_schema = DATABASE()
  AND table_name = 'integer_metadata'
ORDER BY ordinal_position`,
				Expected: []sql.Row{
					{"i8", "decimal(4,1)"},
					{"u8", "decimal(4,1)"},
					{"i16", "decimal(6,1)"},
					{"u16", "decimal(6,1)"},
					{"i24", "decimal(9,1)"},
					{"u24", "decimal(9,1)"},
					{"i32", "decimal(11,1)"},
					{"u32", "decimal(11,1)"},
					{"i64", "decimal(20,1)"},
					{"u64", "decimal(21,1)"},
				},
			},
			{
				Query: `
CREATE TABLE same_int_metadata AS
SELECT
    GREATEST(i8, i8) AS i8,
    GREATEST(i16, i16) AS i16,
    GREATEST(i24, i24) AS i24,
    GREATEST(i32, i32) AS i32,
    GREATEST(i64, i64) AS i64,
	GREATEST(u8, u8) AS u8,
    GREATEST(u16, u16) AS u16,
    GREATEST(u24, u24) AS u24,
    GREATEST(u32, u32) AS u32,
    GREATEST(u64, u64) AS u64
FROM integer_values;`,
				Expected: []sql.Row{{types.NewOkResult(0)}},
			},
			{
				Query: `
SELECT
    column_name,
    column_type
FROM information_schema.columns
WHERE table_schema = DATABASE()
  AND table_name = 'same_int_metadata'
ORDER BY ordinal_position;`,
				Expected: []sql.Row{
					{"i8", "int"},
					{"i16", "int"},
					{"i24", "int"},
					{"i32", "int"},
					{"i64", "bigint"},
					{"u8", "int unsigned"},
					{"u16", "int unsigned"},
					{"u24", "int unsigned"},
					{"u32", "int unsigned"},
					{"u64", "bigint unsigned"},
				},
			},
			{
				Query: `
CREATE TABLE int_uint_metadata AS
SELECT
    GREATEST(i8, u8) AS i8u8,
    GREATEST(i16, u16) AS i16u16,
    GREATEST(i24, u24) AS i24u24,
    GREATEST(i32, u32) AS i32u32,
    GREATEST(i64, u64) AS i64u64,
    GREATEST(i8, u64) AS i8u64
FROM integer_values;`,
				Expected: []sql.Row{{types.NewOkResult(0)}},
			},
			{
				Query: `
SELECT
    column_name,
    column_type
FROM information_schema.columns
WHERE table_schema = DATABASE()
  AND table_name = 'int_uint_metadata'
ORDER BY ordinal_position;`,
				Expected: []sql.Row{
					{"i8u8", "int"},
					{"i16u16", "int"},
					{"i24u24", "int"},
					{"i32u32", "bigint"}, // MySQL returns "int" here, but that's their problem
					{"i64u64", "decimal(20,0)"},
					{"i8u64", "decimal(20,0)"},
				},
			},
		},
	},
	{
		// https://github.com/dolthub/dolt/issues/12118
		Name: "coalesce of an integer column with a decimal literal keeps the integer value",
		SetUpScript: []string{
			"CREATE TABLE t0 (a INT);",
			"INSERT INTO t0 VALUES (1000), (2), (NULL);",
			"CREATE TABLE t1 (b BIGINT, y YEAR, k BIT(1));",
			"INSERT INTO t1 VALUES (9223372036854775807, NULL, NULL);",
		},
		Assertions: []ScriptTestAssertion{
			{
				Dialect:  "mysql",
				Query:    "SELECT * FROM t0 WHERE COALESCE(1.5, a) > 1 ORDER BY a;",
				Expected: []sql.Row{{nil}, {2}, {1000}},
			},
			{
				Dialect:  "mysql",
				Query:    "SELECT * FROM t0 WHERE COALESCE(a, 1.5) > 1 ORDER BY a;",
				Expected: []sql.Row{{nil}, {2}, {1000}},
			},
			{
				Dialect:  "mysql",
				Query:    "SELECT a, COALESCE(a, 1.5) FROM t0 ORDER BY a;",
				Expected: []sql.Row{{nil, "1.5"}, {2, "2.0"}, {1000, "1000.0"}},
			},
			{
				Query:    "SELECT COUNT(*) FROM t0 WHERE COALESCE(a, 1.5) > 1;",
				Expected: []sql.Row{{3}},
			},
			{
				Query:    "SELECT SUM(COALESCE(a, 1.5)) FROM t0;",
				Expected: []sql.Row{{"1003.5"}},
			},
			{
				Query:    "SELECT a FROM t0 WHERE a IS NOT NULL AND COALESCE(a, 1.5) > 1 ORDER BY a;",
				Expected: []sql.Row{{2}, {1000}},
			},
			{
				Query:    "SELECT a, b, COALESCE(a, 1.5, b) FROM t0, t1 WHERE a = 1000;",
				Expected: []sql.Row{{1000, int64(9223372036854775807), "1000.0"}},
			},
			{
				Query:    "SELECT COALESCE(y, 1.5), COALESCE(1.5, y), COALESCE(k, 1.5), COALESCE(1.5, k) FROM t1;",
				Expected: []sql.Row{{"1.5", "1.5", "1.5", "1.5"}},
			},
		},
	},
}

var ForkRetainedProcedureLogicTests = []ScriptTest{
	{
		Dialect: "mysql",
		Name:    "EXIT HANDLER FOR SQLEXCEPTION with multiple queries",
		SetUpScript: []string{
			`CREATE TABLE t1 (pk BIGINT PRIMARY KEY);`,
			`CREATE PROCEDURE p1()
BEGIN
	DECLARE EXIT HANDLER FOR SQLEXCEPTION
	BEGIN
		SET @var1 = 1;
		SET @var2 = 2;
		SET @var3 = 3;
	END;
	INSERT INTO TABLE_THAT_DOES_NOT_EXIST VALUES(1);
	SELECT 'IMPOSSIBLE' AS RESULT;
END;`,
			`CREATE PROCEDURE p2()
BEGIN
	DECLARE EXIT HANDLER FOR SQLEXCEPTION
	BEGIN
		INSERT INTO t1 VALUES(1);
		INSERT INTO t1 VALUES(2);
		INSERT INTO t1 VALUES(3);
	END;
	INSERT INTO TABLE_THAT_DOES_NOT_EXIST VALUES(1);
	SELECT 'IMPOSSIBLE' AS RESULT;
END;`,
			`CREATE PROCEDURE p3()
BEGIN
	DECLARE EXIT HANDLER FOR SQLEXCEPTION
	BEGIN
		INSERT INTO TABLE_THAT_DOES_NOT_EXIST VALUES(1);
	END;
	INSERT INTO TABLE_THAT_DOES_NOT_EXIST VALUES(1);
	SELECT 'IMPOSSIBLE' AS RESULT;
END;`,
		},
		Assertions: []ScriptTestAssertion{
			{
				Query: "CALL p1();",
				Expected: []sql.Row{
					{types.NewOkResult(0)},
				},
			},
			{
				Query: "SELECT @var1, @var2, @var3;",
				Expected: []sql.Row{
					{1, 2, 3},
				},
			},
			{
				Query: "CALL p2();",
				Expected: []sql.Row{
					{types.NewOkResult(0)}, // TODO: should be 1 Row Affected
				},
			},
			{
				Query: "SELECT * FROM t1;",
				Expected: []sql.Row{
					{1},
					{2},
					{3},
				},
			},
			{
				Query:       "CALL p3()",
				ExpectedErr: sql.ErrTableNotFound,
			},
		},
	},
	{
		Name: "EXIT handler preserves conditionals and loops",
		SetUpScript: []string{
			`CREATE PROCEDURE guarded_handler()
BEGIN
 DECLARE EXIT HANDLER FOR SQLEXCEPTION
 BEGIN
  IF @gate = 1 THEN SET @branch = 10; ELSE SET @branch = 20; END IF;
  SET @n = 0;
  WHILE @n < 3 DO SET @n = @n + 1; END WHILE;
  SET @tail = 30;
 END;
 INSERT INTO absent_handler_table VALUES (1);
END`,
		},
		Assertions: []ScriptTestAssertion{
			{Query: "SET @gate=0,@branch=0,@n=0,@tail=0", Expected: []sql.Row{{types.NewOkResult(0)}}},
			{Query: "CALL guarded_handler()", Expected: []sql.Row{{types.NewOkResult(0)}}},
			{Query: "SELECT @branch,@n,@tail", Expected: []sql.Row{{20, 3, 30}}},
			{Query: "SET @gate=1,@branch=0,@n=0,@tail=0", Expected: []sql.Row{{types.NewOkResult(0)}}},
			{Query: "CALL guarded_handler()", Expected: []sql.Row{{types.NewOkResult(0)}}},
			{Query: "SELECT @branch,@n,@tail", Expected: []sql.Row{{10, 3, 30}}},
		},
	},
}

var ForkRetainedTemporalScriptTests = []ScriptTest{
	{
		Dialect: "mysql",
		Name:    "greatest and least with temporal and string arguments",
		SetUpScript: []string{
			"CREATE TABLE t (id INT PRIMARY KEY, ts TIMESTAMP, dt DATETIME);",
			"INSERT INTO t VALUES (1, '2021-01-01 00:00:00', '2021-01-01 00:00:00');",
		},
		Assertions: []ScriptTestAssertion{
			{
				Query:    "UPDATE t SET ts = LEAST('2020-01-01 00:00:00', ts), dt = GREATEST(dt, '2022-01-01 00:00:00');",
				Expected: []sql.Row{{types.OkResult{RowsAffected: 1, Info: plan.UpdateInfo{Matched: 1, Updated: 1}}}},
			},
			{
				Query: "SELECT * FROM t;",
				Expected: []sql.Row{{
					1,
					time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2022, time.January, 1, 0, 0, 0, 0, time.UTC),
				}},
			},
			{
				Query:    "CREATE TABLE x AS SELECT LEAST('2020-01-01', ts) AS a, GREATEST(dt, '2020-01-01 00:00:00') AS b FROM t;",
				Expected: []sql.Row{{types.NewOkResult(1)}},
			},
			{
				// TODO: MySQL is able to infer required minimum required length for varchar, we just use LongText
				// Tracking Issue: https://github.com/dolthub/dolt/issues/12181
				Skip:  true,
				Query: "SHOW CREATE TABLE x;",
				Expected: []sql.Row{{"x", "CREATE TABLE `x` (\n" +
					"  `a` varchar(19),\n" +
					"  `b` varchar(19)\n" +
					") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin"}},
			},
		},
	},
}
