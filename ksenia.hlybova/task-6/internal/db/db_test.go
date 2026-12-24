package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/damnianx/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	sqlSelectNames       = "SELECT name FROM users"
	sqlSelectUniqueNames = "SELECT DISTINCT name FROM users"
)

var (
	errMockQuery = errors.New("mock query failure")
	errMockRows  = errors.New("mock rows iteration failure")
)

type queryFunc func(db.DBService) ([]string, error)

func TestGetNames(t *testing.T) {
	t.Parallel()
	runQueryScenarios(t, sqlSelectNames, db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()
	runQueryScenarios(t, sqlSelectUniqueNames, db.DBService.GetUniqueNames)
}

func runQueryScenarios(t *testing.T, query string, fn queryFunc) {
	t.Helper()

	t.Run("success and query error", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name        string
			rowsData    []string
			expectedErr error
		}{
			{
				name:     "valid rows",
				rowsData: []string{"Alice", "Bob"},
			},
			{
				name:        "query error",
				rowsData:    nil,
				expectedErr: errMockQuery,
			},
		}

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)

		for _, tc := range testCases {
			rows := sqlmock.NewRows([]string{"name"})
			for _, item := range tc.rowsData {
				rows.AddRow(item)
			}

			mock.ExpectQuery(query).
				WillReturnRows(rows).
				WillReturnError(tc.expectedErr)

			res, err := fn(service)
			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.Nil(t, res)

				continue
			}

			require.NoError(t, err)
			require.Equal(t, tc.rowsData, res)
		}

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)

		mock.ExpectQuery(query).
			WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))

		res, err := fn(service)
		require.Error(t, err)
		require.Contains(t, err.Error(), "rows scanning")
		require.Nil(t, res)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows iteration error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			RowError(0, errMockRows)

		mock.ExpectQuery(query).WillReturnRows(rows)

		res, err := fn(service)
		require.ErrorIs(t, err, errMockRows)
		require.Contains(t, err.Error(), "rows error:")
		require.Nil(t, res)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
