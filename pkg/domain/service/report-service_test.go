package service

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"github.com/BloomHealthApp/bloom-health-service/config"
	"github.com/BloomHealthApp/bloom-health-service/pkg/constants"
	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/dto/request"
	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/models/dao"
	"github.com/BloomHealthApp/bloom-health-service/pkg/enums/reportkind"
	"github.com/BloomHealthApp/bloom-health-service/pkg/enums/reportreason"
	"github.com/BloomHealthApp/bloom-health-service/pkg/enums/userrole"
	apperrors "github.com/BloomHealthApp/bloom-health-service/pkg/errors"
	"github.com/BloomHealthApp/bloom-health-service/pkg/infrastructure/mongorepo"
	"github.com/BloomHealthApp/bloom-health-service/pkg/infrastructure/transport/smtp"
	"github.com/BloomHealthApp/bloom-health-service/pkg/logger"
	"github.com/BloomHealthApp/bloom-health-service/pkg/utils/clock"
)

type reportMocks struct {
	reports *mongorepo.MockIReportRepo
	users   *mongorepo.MockIUserRepo
	conns   *mongorepo.MockIConnectionRepo
	blocks  *mongorepo.MockIBlockRepo
	dms     *mongorepo.MockIDirectMessageRepo
	mailer  *smtp.MockIMailer
}

func createReportService(ctrl *gomock.Controller, setup func(m *reportMocks)) IReportService {
	m := &reportMocks{reports: mongorepo.NewMockIReportRepo(ctrl), users: mongorepo.NewMockIUserRepo(ctrl), conns: mongorepo.NewMockIConnectionRepo(ctrl),
		blocks: mongorepo.NewMockIBlockRepo(ctrl), dms: mongorepo.NewMockIDirectMessageRepo(ctrl), mailer: smtp.NewMockIMailer(ctrl)}
	setup(m)
	return NewReportService(logger.NewDiscard(), &config.Store{SupportEmail: "support@bloom.test"}, m.reports, m.users, m.conns, m.blocks, m.dms,
		mongorepo.NewMockIChatMessageRepo(ctrl), mongorepo.NewMockIAssistantCommandRepo(ctrl), m.mailer, clock.NewFake())
}

func reportUser(id string) *request.CreateReportReq {
	return &request.CreateReportReq{Kind: reportkind.User, TargetID: id, Reason: reportreason.Harassment}
}

func TestReportSurvivesAFailedEmail(t *testing.T) {
	ctrl := gomock.NewController(t)
	pair := dao.PairKey("u1", "u2")
	svc := createReportService(ctrl, func(m *reportMocks) {
		m.reports.EXPECT().CountSince(gomock.Any(), "u1", gomock.Any()).Return(0, nil)
		m.conns.EXPECT().ByPair(gomock.Any(), "u1", "u2").Return(&dao.Connection{ID: "c1", PairKey: pair, Status: dao.ConnectionAccepted}, nil)
		m.users.EXPECT().ByID(gomock.Any(), "u2").Return(linkUser("u2"), nil)
		m.dms.EXPECT().List(gomock.Any(), pair, int64(0), int64(0), gomock.Any()).Return([]dao.DirectMessage{
			{SenderID: "u2", Text: "newest"}, {SenderID: "u1", Text: "mine"}, {SenderID: "u2", Text: "oldest"}}, nil)
		m.reports.EXPECT().Insert(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, r *dao.ContentReport) error {
			require.Equal(t, "Riya Sen", r.ReportedName)
			require.Len(t, r.Content, 2, "only the reported person's messages")
			require.Equal(t, "oldest", r.Content[0].Text)
			require.Equal(t, "newest", r.Content[1].Text)
			require.Equal(t, constants.ReportRetention, r.ExpiresAt.Sub(r.CreatedAt))
			return nil
		})
		m.mailer.EXPECT().Send(gomock.Any(), "support@bloom.test", gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("smtp down"))
	})
	resp, herr := svc.Create(context.Background(), actorWithRole(userrole.Owner), reportUser("u2"))
	require.Nil(t, herr)
	require.NotEmpty(t, resp.ID)
}

func TestReportDailyCap(t *testing.T) {
	ctrl := gomock.NewController(t)
	svc := createReportService(ctrl, func(m *reportMocks) {
		m.reports.EXPECT().CountSince(gomock.Any(), "u1", gomock.Any()).Return(constants.ReportDailyCap, nil)
	})
	_, herr := svc.Create(context.Background(), actorWithRole(userrole.Owner), reportUser("u2"))
	require.Equal(t, 429, status(herr))
	require.NotEmpty(t, herr.GetHeaders()["Retry-After"])
}

func TestStrangersCannotBeReported(t *testing.T) {
	ctrl := gomock.NewController(t)
	svc := createReportService(ctrl, func(m *reportMocks) {
		m.reports.EXPECT().CountSince(gomock.Any(), "u1", gomock.Any()).Return(0, nil)
		m.conns.EXPECT().ByPair(gomock.Any(), "u1", "u2").Return(nil, apperrors.ErrRepoNotFound)
		m.blocks.EXPECT().Exists(gomock.Any(), "u1", "u2").Return(false, nil)
	})
	_, herr := svc.Create(context.Background(), actorWithRole(userrole.Owner), reportUser("u2"))
	require.Equal(t, 404, status(herr))
}
