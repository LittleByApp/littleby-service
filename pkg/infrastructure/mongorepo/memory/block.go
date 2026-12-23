package memory

import (
	"context"
	"sort"
	"sync"

	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/models/dao"
	"github.com/BloomHealthApp/bloom-health-service/pkg/infrastructure/mongorepo"
)

type blockKey struct{ blocker, blocked string }

type blockRepo struct {
	mu     sync.Mutex
	blocks map[blockKey]dao.Block
}

func NewBlockRepo() mongorepo.IBlockRepo {
	return &blockRepo{blocks: map[blockKey]dao.Block{}}
}

func (r *blockRepo) Create(_ context.Context, b *dao.Block) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := blockKey{b.BlockerID, b.BlockedID}
	if _, ok := r.blocks[k]; !ok {
		r.blocks[k] = *b
	}
	return nil
}

func (r *blockRepo) Exists(_ context.Context, blockerID, blockedID string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.blocks[blockKey{blockerID, blockedID}]
	return ok, nil
}

func (r *blockRepo) Between(ctx context.Context, a, b string) (bool, error) {
	if ok, _ := r.Exists(ctx, a, b); ok {
		return true, nil
	}
	return r.Exists(ctx, b, a)
}

func (r *blockRepo) List(_ context.Context, blockerID string, limit int) ([]dao.Block, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []dao.Block{}
	for _, b := range r.blocks {
		if b.BlockerID == blockerID {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *blockRepo) Delete(_ context.Context, blockerID, blockedID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.blocks, blockKey{blockerID, blockedID})
	return nil
}

// eraseUser drops every block userID made or is the target of (account erase).
func (r *blockRepo) eraseUser(userID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k := range r.blocks {
		if k.blocker == userID || k.blocked == userID {
			delete(r.blocks, k)
		}
	}
}
