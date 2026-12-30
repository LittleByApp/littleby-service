package dao

import "time"

// Block records that BlockerID doesn't want to be reached by BlockedID. It is separate from Connection because each
// side of a pair can block the other. The blocked user is never told.
type Block struct {
	ID        string    `bson:"_id"`
	BlockerID string    `bson:"blockerId"`
	BlockedID string    `bson:"blockedId"`
	CreatedAt time.Time `bson:"createdAt"`
}
