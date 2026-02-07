package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"url-shortener/internal/config"
	"url-shortener/internal/storage/pg"
)

func setupTestDB(t *testing.T) (*pg.DB, func()) {
	req := testcontainers.ContainerRequest{
		Image:        "postgres:15",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "testuser",
			"POSTGRES_PASSWORD": "testpass",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(10 * time.Second),
	}

	postgresC, err := testcontainers.GenericContainer(context.Background(),
		testcontainers.GenericContainerRequest{
			ContainerRequest: req,
			Started:          true,
		})
	require.NoError(t, err)

	ip, err := postgresC.Host(context.Background())
	require.NoError(t, err)
	port, err := postgresC.MappedPort(context.Background(), "5432")
	require.NoError(t, err)

	dbConfig := config.Config{
		Storage: config.Storage{
			DbUser:     "testuser",
			DbPassword: "testpass",
			DbHost:     ip,
			DbPort:     port.Port(),
			DbName:     "testdb",
		},
	}
	db := pg.New(context.Background(), dbConfig)
	runMigrations(t, db)

	return db, func() {
		db.Close()
		_ = postgresC.Terminate(context.Background())
	}
}

func runMigrations(t *testing.T, db *pg.DB) {
	err := db.Migrate()
	require.NoError(t, err)
}

func TestURLRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo, _ := NewURLRepository(db)
	ctx := context.Background()

	url := "https://example.com"
	alias := "exmpl"

	err := repo.SaveUrl(ctx, url, alias)
	require.NoError(t, err)

	retrievedUrl, err := repo.GetUrl(ctx, alias)
	require.NoError(t, err)
	assert.Equal(t, url, retrievedUrl)

	err = repo.DeleteUrl(ctx, alias)
	require.NoError(t, err)

	_, err = repo.GetUrl(ctx, alias)
	assert.Error(t, err)
}
