package tmplutil_test

import (
	"api/pkg/tmplutil"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRenderQuery_PostgresTypeCastsIgnored(t *testing.T) {
    dir := t.TempDir()
    path := filepath.Join(dir, "q.sql")
    sql := `
-- START: T
SELECT * FROM t WHERE val = :V::float8 AND id = :ID::uuid;
-- END
`
    require.NoError(t, os.WriteFile(path, []byte(sql), 0644))
    eng := tmplutil.NewSQLTemplateEngine(path)

    _, params, err := eng.RenderQuery("T", map[string]any{
        "V":  3.14,
        "ID": "abc",
    })
    require.NoError(t, err)
    require.Equal(t, []any{3.14, "abc"}, params) 
}


func TestRenderQuery_MissingParam(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "queries.sql")
	content := `
-- START: Test
SELECT * FROM t WHERE id = :ID AND name = :Name;
-- END
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))

	engine := tmplutil.NewSQLTemplateEngine(path)

	_, _, err := engine.RenderQuery("Test", map[string]interface{}{
		"ID": 10,
	})
	require.ErrorContains(t, err, "missing parameter: Name")
}

func TestRenderQuery_OracleDatePartsExcluded(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "queries.sql")
	content := `
-- START: OracleDate
SELECT TO_CHAR(sysdate, 'YYYY:MM:DD:HH24:MI:SS') FROM dual WHERE id = :ID;
-- END
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))

	engine := tmplutil.NewSQLTemplateEngine(path)

	_, params, err := engine.RenderQuery("OracleDate", map[string]interface{}{
		"ID": 42,
	})
	require.NoError(t, err)
	require.Equal(t, []interface{}{42}, params)
}
