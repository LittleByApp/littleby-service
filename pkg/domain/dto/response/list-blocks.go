package response

import "time"

// BlockResponse is one person the caller has blocked.
type BlockResponse struct {
	Profile   PublicProfileResponse `json:"profile"`
	BlockedAt time.Time             `json:"blockedAt"`
}

// BlocksResponse is GET /blocks.
type BlocksResponse struct {
	Items []BlockResponse `json:"items"`
}
