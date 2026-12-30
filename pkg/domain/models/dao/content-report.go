package dao

import "time"

// Authors of reported text.
const (
	ReportAuthorReporter = "reporter"
	ReportAuthorReported = "reported"
	ReportAuthorAI       = "ai"
)

// ReportOpen is a new report's status; "closed" is set by hand once it is handled (docs/moderation-runbook.md).
const ReportOpen = "open"

// ContentReport is a user's report, with its own copy of what was reported so that deleting the chat doesn't lose it.
// It holds private text until ExpiresAt: never log or email Content or Note.
type ContentReport struct {
	ID         string `bson:"_id"`
	ReporterID string `bson:"reporterId"`
	Kind       string `bson:"kind"`
	TargetID   string `bson:"targetId"`
	Reason     string `bson:"reason"`
	Note       string `bson:"note,omitempty"`
	// ReportedUserID and ReportedName are set when a person is behind what was reported, not for AI replies.
	ReportedUserID string         `bson:"reportedUserId,omitempty"`
	ReportedName   string         `bson:"reportedName,omitempty"`
	ModelID        string         `bson:"modelId,omitempty"`
	Content        []ReportedText `bson:"content"`
	Status         string         `bson:"status"`
	CreatedAt      time.Time      `bson:"createdAt"`
	ExpiresAt      time.Time      `bson:"expiresAt"`
}

// ReportedText is one copied message, oldest first in ContentReport.Content.
type ReportedText struct {
	Author    string    `bson:"author"`
	Text      string    `bson:"text"`
	CreatedAt time.Time `bson:"createdAt"`
}
