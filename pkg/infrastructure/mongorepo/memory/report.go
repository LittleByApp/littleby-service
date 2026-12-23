package memory

import (
	"context"
	"sync"
	"time"

	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/models/dao"
	"github.com/BloomHealthApp/bloom-health-service/pkg/infrastructure/mongorepo"
)

type reportRepo struct {
	mu      sync.Mutex
	reports []dao.ContentReport
}

func NewReportRepo() mongorepo.IReportRepo { return &reportRepo{} }

func (r *reportRepo) Insert(_ context.Context, rep *dao.ContentReport) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := *rep
	c.Content = append([]dao.ReportedText(nil), rep.Content...)
	r.reports = append(r.reports, c)
	return nil
}

func (r *reportRepo) CountSince(_ context.Context, reporterID string, since time.Time) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for i := range r.reports {
		if r.reports[i].ReporterID == reporterID && !r.reports[i].CreatedAt.Before(since) {
			n++
		}
	}
	return n, nil
}

// ReportsForTest returns every stored report, oldest first (tests only).
func ReportsForTest(repo mongorepo.IReportRepo) []dao.ContentReport {
	r := repo.(*reportRepo)
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]dao.ContentReport(nil), r.reports...)
}

// eraseUser drops every report userID made or is the subject of (account erase).
func (r *reportRepo) eraseUser(userID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	kept := r.reports[:0]
	for _, rep := range r.reports {
		if rep.ReporterID != userID && rep.ReportedUserID != userID {
			kept = append(kept, rep)
		}
	}
	r.reports = kept
}
