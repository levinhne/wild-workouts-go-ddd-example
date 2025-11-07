package service

import (
	"context"
	"fmt"
	"os"
	"strings"

	"cloud.google.com/go/firestore"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/metrics"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/adapters"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/app"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/app/command"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/app/query"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainer/domain/hour"
	"github.com/sirupsen/logrus"
)

func NewApplication(ctx context.Context) app.Application {
	firestoreClient, err := firestore.NewClient(ctx, os.Getenv("GCP_PROJECT"))
	if err != nil {
		panic(err)
	}

	factoryConfig := hour.FactoryConfig{
		MaxWeeksInTheFutureToSet: 6,
		MinUtcHour:               12,
		MaxUtcHour:               20,
	}

	datesRepository := adapters.NewDatesFirestoreRepository(firestoreClient, factoryConfig)

	hourFactory, err := hour.NewFactory(factoryConfig)
	if err != nil {
		panic(err)
	}

	// Chọn repository dựa trên environment variable
	// Options: "firestore" (default), "mysql", "ent"
	repositoryType := strings.ToLower(os.Getenv("REPOSITORY_TYPE"))
	if repositoryType == "" {
		repositoryType = "firestore" // default
	}

	var hourRepository hour.Repository

	switch repositoryType {
	case "ent", "mysql-ent":
		entClient, err := adapters.NewEntClient(buildMySQLDSN())
		if err != nil {
			panic(fmt.Sprintf("failed to create Ent client: %v", err))
		}
		hourRepository = adapters.NewEntHourRepository(entClient, hourFactory)
		logrus.StandardLogger().Info("Using Ent ORM repository")

	case "mysql":
		db, err := adapters.NewMySQLConnection()
		if err != nil {
			panic(fmt.Sprintf("failed to create MySQL connection: %v", err))
		}
		hourRepository = adapters.NewMySQLHourRepository(db, hourFactory)
		logrus.StandardLogger().Info("Using MySQL repository (sqlx)")

	case "firestore":
		fallthrough
	default:
		hourRepository = adapters.NewFirestoreHourRepository(firestoreClient, hourFactory)
		logrus.StandardLogger().Info("Using Firestore repository")
	}

	logger := logrus.NewEntry(logrus.StandardLogger())
	metricsClient := metrics.NoOp{}

	return app.Application{
		Commands: app.Commands{
			CancelTraining:       command.NewCancelTrainingHandler(hourRepository, logger, metricsClient),
			ScheduleTraining:     command.NewScheduleTrainingHandler(hourRepository, logger, metricsClient),
			MakeHoursAvailable:   command.NewMakeHoursAvailableHandler(hourRepository, logger, metricsClient),
			MakeHoursUnavailable: command.NewMakeHoursUnavailableHandler(hourRepository, logger, metricsClient),
		},
		Queries: app.Queries{
			HourAvailability:      query.NewHourAvailabilityHandler(hourRepository, logger, metricsClient),
			TrainerAvailableHours: query.NewAvailableHoursHandler(datesRepository, logger, metricsClient),
		},
	}
}

// buildMySQLDSN builds MySQL DSN from environment variables
func buildMySQLDSN() string {
	user := os.Getenv("MYSQL_USER")
	if user == "" {
		user = "root"
	}

	password := os.Getenv("MYSQL_PASSWORD")
	if password == "" {
		password = "password"
	}

	addr := os.Getenv("MYSQL_ADDR")
	if addr == "" {
		addr = "localhost:3306"
	}

	database := os.Getenv("MYSQL_DATABASE")
	if database == "" {
		database = "wild_workouts"
	}

	// Format: user:password@tcp(host:port)/dbname?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci",
		user, password, addr, database)
}
