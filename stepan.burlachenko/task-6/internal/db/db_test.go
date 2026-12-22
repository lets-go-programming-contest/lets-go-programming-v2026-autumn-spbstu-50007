package db

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T) (DBService, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		if err := db.Close(); err != nil {
			t.Errorf("Closing database: %v", err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("Unmet SQL expectations: %v", err)
		}
	})

	return New(db), mock
}

func TestGetNames(t *testing.T) {
	testNameQuery(t, "SELECT name FROM users", DBService.GetNames,
		[]string{"Anna", "Ivan", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	testNameQuery(t, "SELECT DISTINCT name FROM users", DBService.GetUniqueNames,
		[]string{"Anna", "Ivan"})
}

func testNameQuery(t *testing.T, query string, getNames func(DBService) ([]string, error), want []string) {
	t.Run("success", func(t *testing.T) {
		service, mock := newTestService(t)

		rows := sqlmock.NewRows([]string{"name"})
		for _, name := range want {
			rows.AddRow(name)
		}

		mock.ExpectQuery(query).WithoutArgs().WillReturnRows(rows).RowsWillBeClosed()

		result, err := getNames(service)

		require.NoError(t, err)
		require.Equal(t, want, result)
	})

	t.Run("empty", func(t *testing.T) {
		service, mock := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"})
		mock.ExpectQuery(query).WithoutArgs().WillReturnRows(rows).RowsWillBeClosed()

		result, err := getNames(service)

		require.NoError(t, err)
		require.Empty(t, result)
	})

	t.Run("query error", func(t *testing.T) {
		service, mock := newTestService(t)
		wantErr := errors.New("database unavailable")
		mock.ExpectQuery(query).WithoutArgs().WillReturnError(wantErr)

		result, err := getNames(service)

		require.ErrorIs(t, err, wantErr)
		require.ErrorContains(t, err, "db query:")
		require.Nil(t, result)
	})

	t.Run("scan error", func(t *testing.T) {
		service, mock := newTestService(t)

		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow(nil)
		mock.ExpectQuery(query).WithoutArgs().WillReturnRows(rows).RowsWillBeClosed()

		result, err := getNames(service)

		require.ErrorContains(t, err, "rows scanning:")
		require.Nil(t, result)
	})

	t.Run("rows error", func(t *testing.T) {
		service, mock := newTestService(t)
		wantErr := errors.New("connection lost")

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Anna").
			AddRow("Ivan").
			RowError(1, wantErr)
		mock.ExpectQuery(query).WithoutArgs().WillReturnRows(rows).RowsWillBeClosed()

		result, err := getNames(service)

		require.ErrorIs(t, err, wantErr)
		require.ErrorContains(t, err, "rows error:")
		require.Nil(t, result)
	})
}
