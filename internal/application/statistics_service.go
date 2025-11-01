package application

import (
	"context"
	"equipmentstats/internal/domain"
	"equipmentstats/internal/infrastructure/db"
)

func CPEStatistics(ctx context.Context) ([]domain.InsertedStat, error) {
	tx, err := db.NewTransaction(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	stats, err := db.InsertCPEStats(tx)
	if err != nil {
		return nil, err
	}
	return stats, tx.Commit()
}

func STBStatistics(ctx context.Context) ([]domain.InsertedStat, error) {
	tx, err := db.NewTransaction(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	stats, err := db.InsertSTBStats(tx)
	if err != nil {
		return nil, err
	}
	return stats, tx.Commit()
}

func ONUStatistics(ctx context.Context) ([]domain.InsertedStat, error) {
	tx, err := db.NewTransaction(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	stats, err := db.InsertONUStats(tx)
	if err != nil {
		return nil, err
	}
	return stats, tx.Commit()
}
