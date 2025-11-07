package adapters

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters/ent"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/domain/hour"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEntHourRepository tests the Ent-based hour repository
// This test uses SQLite in-memory database for faster testing
func TestEntHourRepository(t *testing.T) {
	// Sử dụng SQLite in-memory cho testing (nhanh hơn MySQL)
	// Note: Cần thêm dependency: go get github.com/mattn/go-sqlite3
	client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	require.NoError(t, err)
	defer client.Close()

	ctx := context.Background()

	// Create schema
	err = client.Schema.Create(ctx)
	require.NoError(t, err)

	factoryConfig := hour.FactoryConfig{
		MaxWeeksInTheFutureToSet: 6,
		MinUtcHour:               12,
		MaxUtcHour:               20,
	}

	hourFactory, err := hour.NewFactory(factoryConfig)
	require.NoError(t, err)

	repo := NewEntHourRepository(client, hourFactory)

	// Calculate a valid hour (next day, within valid UTC hours)
	now := time.Now()
	hourTime := time.Date(
		now.Year(),
		now.Month(),
		now.Day()+1,
		15, // 15:00 UTC (within 12-20 range)
		0,
		0,
		0,
		time.UTC,
	).Truncate(time.Hour)

	t.Run("GetHour returns not available by default", func(t *testing.T) {
		h, err := repo.GetHour(ctx, hourTime)
		require.NoError(t, err)
		assert.False(t, h.IsAvailable())
		assert.Equal(t, hour.NotAvailable, h.Availability())
	})

	t.Run("UpdateHour makes hour available", func(t *testing.T) {
		err := repo.UpdateHour(ctx, hourTime, func(h *hour.Hour) (*hour.Hour, error) {
			return h.MakeAvailable()
		})
		require.NoError(t, err)

		// Verify update
		h, err := repo.GetHour(ctx, hourTime)
		require.NoError(t, err)
		assert.True(t, h.IsAvailable())
		assert.Equal(t, hour.Available, h.Availability())
	})

	t.Run("UpdateHour schedules training", func(t *testing.T) {
		hourTime2 := hourTime.Add(1 * time.Hour)

		err := repo.UpdateHour(ctx, hourTime2, func(h *hour.Hour) (*hour.Hour, error) {
			return h.ScheduleTraining()
		})
		require.NoError(t, err)

		// Verify update
		h, err := repo.GetHour(ctx, hourTime2)
		require.NoError(t, err)
		assert.True(t, h.HasTrainingScheduled())
		assert.Equal(t, hour.TrainingScheduled, h.Availability())
	})

	t.Run("UpdateHour cancels training", func(t *testing.T) {
		hourTime3 := hourTime.Add(2 * time.Hour)

		// First schedule
		err := repo.UpdateHour(ctx, hourTime3, func(h *hour.Hour) (*hour.Hour, error) {
			return h.ScheduleTraining()
		})
		require.NoError(t, err)

		// Then cancel
		err = repo.UpdateHour(ctx, hourTime3, func(h *hour.Hour) (*hour.Hour, error) {
			return h.CancelTraining()
		})
		require.NoError(t, err)

		// Verify cancellation
		h, err := repo.GetHour(ctx, hourTime3)
		require.NoError(t, err)
		assert.False(t, h.HasTrainingScheduled())
		assert.Equal(t, hour.Available, h.Availability())
	})

	t.Run("Concurrent updates are handled correctly", func(t *testing.T) {
		hourTime4 := hourTime.Add(3 * time.Hour)

		// Simulate concurrent updates
		done := make(chan error, 2)

		go func() {
			err := repo.UpdateHour(ctx, hourTime4, func(h *hour.Hour) (*hour.Hour, error) {
				return h.MakeAvailable()
			})
			done <- err
		}()

		go func() {
			err := repo.UpdateHour(ctx, hourTime4, func(h *hour.Hour) (*hour.Hour, error) {
				return h.ScheduleTraining()
			})
			done <- err
		}()

		// Wait for both to complete
		err1 := <-done
		err2 := <-done

		// At least one should succeed
		assert.True(t, err1 == nil || err2 == nil, "At least one update should succeed")

		// Verify final state
		h, err := repo.GetHour(ctx, hourTime4)
		require.NoError(t, err)
		// Final state should be either Available or TrainingScheduled
		assert.True(t, h.IsAvailable() || h.HasTrainingScheduled())
	})
}

// TestEntHourRepositoryWithMySQL tests with actual MySQL connection
// This test requires MySQL to be running and configured
// Uncomment and run manually if needed
/*
func TestEntHourRepositoryWithMySQL(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping MySQL integration test")
	}

	dsn := buildMySQLDSN()
	client, err := NewEntClient(dsn)
	require.NoError(t, err)
	defer client.Close()

	ctx := context.Background()

	factoryConfig := hour.FactoryConfig{
		MaxWeeksInTheFutureToSet: 6,
		MinUtcHour:               12,
		MaxUtcHour:               20,
	}

	hourFactory, err := hour.NewFactory(factoryConfig)
	require.NoError(t, err)

	repo := NewEntHourRepository(client, hourFactory)

	hourTime := time.Now().Add(24 * time.Hour).Truncate(time.Hour)

	// Clean up after test
	defer func() {
		_, _ = client.Hour.Delete().Where(hour.HourEQ(hourTime.UTC())).Exec(ctx)
	}()

	// Test basic operations
	h, err := repo.GetHour(ctx, hourTime)
	require.NoError(t, err)
	assert.False(t, h.IsAvailable())

	err = repo.UpdateHour(ctx, hourTime, func(h *hour.Hour) (*hour.Hour, error) {
		return h.MakeAvailable()
	})
	require.NoError(t, err)

	h, err = repo.GetHour(ctx, hourTime)
	require.NoError(t, err)
	assert.True(t, h.IsAvailable())
}
*/
