package mongorepo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/BloomHealthApp/bloom-health-service/pkg/constants"
	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/models/dao"
	"github.com/BloomHealthApp/bloom-health-service/pkg/drivers"
	"github.com/BloomHealthApp/bloom-health-service/pkg/logger"
)

// IBlockRepo persists who has blocked whom.
type IBlockRepo interface {
	// Create saves b; it does nothing when the blocker has already blocked that user.
	Create(ctx context.Context, b *dao.Block) error
	// Exists reports whether blockerID has blocked blockedID.
	Exists(ctx context.Context, blockerID, blockedID string) (bool, error)
	// Between reports whether either user has blocked the other.
	Between(ctx context.Context, a, b string) (bool, error)
	// List returns the users blockerID has blocked, newest first, at most limit.
	List(ctx context.Context, blockerID string, limit int) ([]dao.Block, error)
	// Delete unblocks; it does nothing when there is no such block.
	Delete(ctx context.Context, blockerID, blockedID string) error
}

type blockRepo struct {
	db  drivers.IMongoDB
	log logger.ILogger
}

func NewBlockRepo(db drivers.IMongoDB, log logger.ILogger) IBlockRepo {
	return &blockRepo{db: db, log: log}
}

func (r *blockRepo) coll() *mongo.Collection {
	return r.db.Database().Collection(constants.CollBlocks)
}

func blockOf(blockerID, blockedID string) bson.D {
	return bson.D{{Key: "blockerId", Value: blockerID}, {Key: "blockedId", Value: blockedID}}
}

func (r *blockRepo) Create(ctx context.Context, b *dao.Block) error {
	_, err := r.coll().InsertOne(ctx, b)
	if isDup(err) {
		return nil
	}
	return err
}

func (r *blockRepo) any(ctx context.Context, filter bson.D) (bool, error) {
	n, err := r.coll().CountDocuments(ctx, filter, options.Count().SetLimit(1))
	return n > 0, err
}

func (r *blockRepo) Exists(ctx context.Context, blockerID, blockedID string) (bool, error) {
	return r.any(ctx, blockOf(blockerID, blockedID))
}

func (r *blockRepo) Between(ctx context.Context, a, b string) (bool, error) {
	return r.any(ctx, bson.D{{Key: "$or", Value: bson.A{blockOf(a, b), blockOf(b, a)}}})
}

func (r *blockRepo) List(ctx context.Context, blockerID string, limit int) ([]dao.Block, error) {
	cur, err := r.coll().Find(ctx, bson.D{{Key: "blockerId", Value: blockerID}},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	out := []dao.Block{}
	return out, cur.All(ctx, &out)
}

func (r *blockRepo) Delete(ctx context.Context, blockerID, blockedID string) error {
	_, err := r.coll().DeleteOne(ctx, blockOf(blockerID, blockedID))
	return err
}
