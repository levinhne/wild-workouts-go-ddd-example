package adapters

import (
	"context"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters/ent"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters/ent/hour"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/domain/hour"
	"github.com/pkg/errors"
)

// EntHourRepository implements hour.Repository using Ent ORM
type EntHourRepository struct {
	client      *ent.Client
	hourFactory hour.Factory
}

// NewEntHourRepository creates a new Ent-based hour repository
func NewEntHourRepository(client *ent.Client, hourFactory hour.Factory) *EntHourRepository {
	if client == nil {
		panic("missing ent client")
	}
	if hourFactory.IsZero() {
		panic("missing hourFactory")
	}

	return &EntHourRepository{
		client:      client,
		hourFactory: hourFactory,
	}
}

// GetHour retrieves an hour from the database, or returns a default not-available hour if not found
func (r *EntHourRepository) GetHour(ctx context.Context, hourTime time.Time) (*hour.Hour, error) {
	entHour, err := r.client.Hour.
		Query().
		Where(hour.HourEQ(hourTime.UTC())).
		Only(ctx)

	if ent.IsNotFound(err) {
		// Hour doesn't exist in DB, return default not available hour
		return r.hourFactory.NewNotAvailableHour(hourTime)
	}
	if err != nil {
		return nil, errors.Wrap(err, "unable to get hour from database")
	}

	availability, err := hour.NewAvailabilityFromString(entHour.Availability)
	if err != nil {
		return nil, errors.Wrap(err, "invalid availability value")
	}

	domainHour, err := r.hourFactory.UnmarshalHourFromDatabase(
		entHour.Hour.Local(),
		availability,
	)
	if err != nil {
		return nil, errors.Wrap(err, "unable to create domain hour")
	}

	return domainHour, nil
}

// UpdateHour updates an hour using a domain update function within a transaction
func (r *EntHourRepository) UpdateHour(
	ctx context.Context,
	hourTime time.Time,
	updateFn func(h *hour.Hour) (*hour.Hour, error),
) error {
	return r.client.WithTx(ctx, func(tx *ent.Tx) error {
		entHour, err := tx.Hour.
			Query().
			Where(hour.HourEQ(hourTime.UTC())).
			Only(ctx)

		var domainHour *hour.Hour

		if ent.IsNotFound(err) {
			// Create new hour if doesn't exist
			domainHour, err = r.hourFactory.NewNotAvailableHour(hourTime)
			if err != nil {
				return errors.Wrap(err, "unable to create default hour")
			}
			entHour, err = r.createEntHour(ctx, tx, domainHour)
			if err != nil {
				return errors.Wrap(err, "unable to create hour in database")
			}
			// Re-fetch to get the created entity
			domainHour, err = r.hourFactory.UnmarshalHourFromDatabase(
				entHour.Hour.Local(),
				hour.NotAvailable,
			)
			if err != nil {
				return errors.Wrap(err, "unable to create domain hour from created entity")
			}
		} else if err != nil {
			return errors.Wrap(err, "unable to get hour from database")
		} else {
			// Convert Ent entity to domain entity
			availability, err := hour.NewAvailabilityFromString(entHour.Availability)
			if err != nil {
				return errors.Wrap(err, "invalid availability value")
			}

			domainHour, err = r.hourFactory.UnmarshalHourFromDatabase(
				entHour.Hour.Local(),
				availability,
			)
			if err != nil {
				return errors.Wrap(err, "unable to create domain hour")
			}
		}

		// Apply domain update
		updatedDomainHour, err := updateFn(domainHour)
		if err != nil {
			return errors.Wrap(err, "unable to update hour")
		}

		// Update Ent entity
		_, err = tx.Hour.
			UpdateOneID(entHour.ID).
			SetAvailability(updatedDomainHour.Availability().String()).
			SetUpdatedAt(time.Now()).
			Save(ctx)

		return errors.Wrap(err, "unable to save updated hour")
	})
}

// createEntHour creates a new hour entity in the database
func (r *EntHourRepository) createEntHour(
	ctx context.Context,
	tx *ent.Tx,
	domainHour *hour.Hour,
) (*ent.Hour, error) {
	return tx.Hour.
		Create().
		SetHour(domainHour.Time().UTC()).
		SetAvailability(domainHour.Availability().String()).
		Save(ctx)
}

// NewEntClient creates a new Ent client for MySQL with auto-migration
func NewEntClient(dsn string) (*ent.Client, error) {
	client, err := ent.Open("mysql", dsn)
	if err != nil {
		return nil, errors.Wrap(err, "failed opening connection to mysql")
	}

	// Run the auto migration tool.
	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		client.Close()
		return nil, errors.Wrap(err, "failed creating schema resources")
	}

	return client, nil
}

// Close closes the Ent client connection
func (r *EntHourRepository) Close() error {
	return r.client.Close()
}
