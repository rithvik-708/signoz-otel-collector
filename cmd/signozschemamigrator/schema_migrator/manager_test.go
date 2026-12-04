package schemamigrator

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateDatabaseSQL(t *testing.T) {
	testCases := []struct {
		name     string
		database string
		cluster  string
		want     string
	}{
		{
			name:     "WithCluster",
			database: "signoz_logs",
			cluster:  "cluster",
			want:     "CREATE DATABASE IF NOT EXISTS signoz_logs ON CLUSTER cluster",
		},
		{
			name:     "EmptyCluster",
			database: "signoz_traces",
			cluster:  "",
			want:     "CREATE DATABASE IF NOT EXISTS signoz_traces",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, CreateDatabaseSQL(testCase.database, testCase.cluster))
		})
	}
}

func TestUpdateMigrationEntrySQL(t *testing.T) {
	testCases := []struct {
		name     string
		database string
		cluster  string
		want     string
	}{
		{
			name:     "WithCluster",
			database: "signoz_metrics",
			cluster:  "prod",
			want:     "ALTER TABLE signoz_metrics.schema_migrations_v2 ON CLUSTER prod UPDATE status = $1, error = $2, updated_at = $3 WHERE migration_id = $4",
		},
		{
			name:     "EmptyCluster",
			database: "signoz_meter",
			cluster:  "",
			want:     "ALTER TABLE signoz_meter.schema_migrations_v2 UPDATE status = $1, error = $2, updated_at = $3 WHERE migration_id = $4",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, updateMigrationEntrySQL(testCase.database, testCase.cluster))
		})
	}
}

func TestWaitDistributedDDLQueue_EmptyCluster_SkipsQueue(t *testing.T) {
	manager := &MigrationManager{}

	assert.NoError(t, manager.WaitDistributedDDLQueue(context.Background()))
}
