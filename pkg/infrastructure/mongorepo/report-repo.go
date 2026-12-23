package mongorepo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/BloomHealthApp/bloom-health-service/pkg/constants"
	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/models/dao"
	"github.com/BloomHealthApp/bloom-health-service/pkg/drivers"
	"github.com/BloomHealthApp/bloom-health-service/pkg/logger"
)

// IReportRepo persists content reports. They are read in MongoDB, not through the API.
type IReportRepo interface {
	Insert(ctx context.Context, r *dao.ContentReport) error
	// CountSince counts the reports reporterID made at or after since.
	CountSince(ctx context.Context, reporterID string, since time.Time) (int, error)
}

type reportRepo struct {
	db  drivers.IMongoDB
	log logger.ILogger
}

func NewReportRepo(db drivers.IMongoDB, log logger.ILogger) IReportRepo {
	return &reportRepo{db: db, log: log}
}

func (r *reportRepo) coll() *mongo.Collection {
	return r.db.Database().Collection(constants.CollReports)
}

func (r *reportRepo) Insert(ctx context.Context, rep *dao.ContentReport) error {
	_, err := r.coll().InsertOne(ctx, rep)
	return err
}

func (r *reportRepo) CountSince(ctx context.Context, reporterID string, since time.Time) (int, error) {
	n, err := r.coll().CountDocuments(ctx, bson.D{{Key: "reporterId", Value: reporterID},
		{Key: "createdAt", Value: bson.D{{Key: "$gte", Value: since}}}})
	return int(n), err
}
