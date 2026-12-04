package schemamigrator

import (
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
