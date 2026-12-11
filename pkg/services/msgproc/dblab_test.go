/*
2026 © Postgres.ai
*/

package msgproc

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/postgres-ai/joe/pkg/models"
)

func TestBuildPoolConfig_ForcesUTF8ClientEncoding(t *testing.T) {
	cfg, err := buildPoolConfig(models.Clone{
		Name:     "postgres",
		Host:     "127.0.0.1",
		Port:     "6000",
		Username: "joe_user",
		Password: "secret",
		SSLMode:  "prefer",
	})
	require.NoError(t, err)
	assert.Equal(t, pgx.QueryExecModeSimpleProtocol, cfg.ConnConfig.DefaultQueryExecMode)
	assert.Equal(t, "UTF8", cfg.ConnConfig.RuntimeParams["client_encoding"])
}
