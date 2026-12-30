package service

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/BloomHealthApp/bloom-health-service/config"
	"github.com/BloomHealthApp/bloom-health-service/pkg/constants"
	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/bo"
	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/dto/request"
	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/dto/response"
	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/models/dao"
	"github.com/BloomHealthApp/bloom-health-service/pkg/enums/chatrole"
	"github.com/BloomHealthApp/bloom-health-service/pkg/enums/chatstatus"
	"github.com/BloomHealthApp/bloom-health-service/pkg/enums/reportkind"
	apperrors "github.com/BloomHealthApp/bloom-health-service/pkg/errors"
	"github.com/BloomHealthApp/bloom-health-service/pkg/infrastructure/mongorepo"
	"github.com/BloomHealthApp/bloom-health-service/pkg/infrastructure/transport/smtp"
	"github.com/BloomHealthApp/bloom-health-service/pkg/logger"
	"github.com/BloomHealthApp/bloom-health-service/pkg/utils/clock"
)

// IReportService takes reports of AI replies, friends' messages and people.
type IReportService interface {
	// Create saves a report with its own copy of the reported text and alerts support. Anything the caller couldn't
	// already see is the same 404.
	Create(ctx context.Context, actor *bo.Actor, req *request.CreateReportReq) (*response.ReportResponse, apperrors.IHttpError)
}

type reportService struct {
	log         logger.ILogger
	cfg         *config.Store
	reports     mongorepo.IReportRepo
	users       mongorepo.IUserRepo
	connections mongorepo.IConnectionRepo
	blocks      mongorepo.IBlockRepo
	dms         mongorepo.IDirectMessageRepo
	chat        mongorepo.IChatMessageRepo
	commands    mongorepo.IAssistantCommandRepo
	mailer      smtp.IMailer
	clock       clock.Clock
}

func NewReportService(log logger.ILogger, cfg *config.Store, reports mongorepo.IReportRepo, users mongorepo.IUserRepo,
	connections mongorepo.IConnectionRepo, blocks mongorepo.IBlockRepo, dms mongorepo.IDirectMessageRepo, chat mongorepo.IChatMessageRepo,
	commands mongorepo.IAssistantCommandRepo, mailer smtp.IMailer, clk clock.Clock) IReportService {
	return &reportService{log: log, cfg: cfg, reports: reports, users: users, connections: connections, blocks: blocks, dms: dms,
		chat: chat, commands: commands, mailer: mailer, clock: clk}
}

func (s *reportService) Create(ctx context.Context, actor *bo.Actor, req *request.CreateReportReq) (*response.ReportResponse, apperrors.IHttpError) {
	me := actor.User.ID
	now := s.clock.Now().UTC()
	dayStart, retry := utcDayStart(now)
	n, err := s.reports.CountSince(ctx, me, dayStart)
	if err != nil {
		return nil, internalErr(s.log, ctx, "report: daily count failed", err)
	}
	if n >= constants.ReportDailyCap {
		return nil, apperrors.TooManyRequestsError("you've sent a lot of reports today, try again tomorrow", strconv.Itoa(retry))
	}
	rep := &dao.ContentReport{ID: uuid.NewString(), ReporterID: me, Kind: req.Kind, TargetID: req.TargetID, Reason: req.Reason, Note: req.Note,
		Content: []dao.ReportedText{}, Status: dao.ReportOpen, CreatedAt: now, ExpiresAt: now.Add(constants.ReportRetention)}
	switch req.Kind {
	case reportkind.AIMessage:
		err = s.copyAIMessage(ctx, rep)
	case reportkind.AssistantCommand:
		err = s.copyCommand(ctx, rep)
	case reportkind.DirectMessage:
		err = s.copyDirectMessage(ctx, rep)
	default:
		err = s.copyUser(ctx, rep)
	}
	if apperrors.IsNotFound(err) {
		return nil, apperrors.NotFoundError("nothing to report here any more")
	}
	if err != nil {
		return nil, internalErr(s.log, ctx, "report: content lookup failed", err)
	}
	if err := s.reports.Insert(ctx, rep); err != nil {
		return nil, internalErr(s.log, ctx, "report: insert failed", err)
	}
	s.alert(ctx, rep)
	return &response.ReportResponse{ID: rep.ID}, nil
}

// copyAIMessage copies the caller's own chat reply and the question before it.
func (s *reportService) copyAIMessage(ctx context.Context, rep *dao.ContentReport) error {
	m, err := s.chat.Get(ctx, rep.ReporterID, rep.TargetID)
	if err != nil {
		return err
	}
	if m.Role != chatrole.Assistant || m.Status != chatstatus.Succeeded {
		return apperrors.ErrRepoNotFound
	}
	if m.Idx > 0 {
		prev, err := s.chat.ListForSession(ctx, m.SessionID, m.Idx, 1)
		if err != nil {
			return err
		}
		if len(prev) == 1 && prev[0].Role == chatrole.User {
			rep.Content = append(rep.Content, dao.ReportedText{Author: dao.ReportAuthorReporter, Text: prev[0].Content, CreatedAt: prev[0].CreatedAt})
		}
	}
	rep.ModelID = m.ModelID
	rep.Content = append(rep.Content, dao.ReportedText{Author: dao.ReportAuthorAI, Text: m.Content, CreatedAt: m.CreatedAt})
	return nil
}

// copyCommand copies what the assistant answered or proposed. The caller's own words aren't there to copy: the worker
// empties them once a command is answered.
func (s *reportService) copyCommand(ctx context.Context, rep *dao.ContentReport) error {
	cmd, err := s.commands.Get(ctx, rep.ReporterID, rep.TargetID)
	if err != nil {
		return err
	}
	if cmd.Status != chatstatus.Succeeded {
		return apperrors.ErrRepoNotFound
	}
	reply := []string{}
	if t := strings.TrimSpace(cmd.Content); t != "" {
		reply = append(reply, t)
	}
	for _, c := range cmd.ToolCalls {
		reply = append(reply, c.Name+" "+c.Arguments)
	}
	rep.ModelID = cmd.Model
	rep.Content = append(rep.Content, dao.ReportedText{Author: dao.ReportAuthorAI, Text: strings.Join(reply, "\n"), CreatedAt: cmd.UpdatedAt})
	return nil
}

// copyDirectMessage copies one message that was sent to the caller.
func (s *reportService) copyDirectMessage(ctx context.Context, rep *dao.ContentReport) error {
	m, err := s.dms.ByID(ctx, rep.TargetID)
	if err != nil {
		return err
	}
	if m.SenderID == rep.ReporterID || m.PairKey != dao.PairKey(rep.ReporterID, m.SenderID) {
		return apperrors.ErrRepoNotFound
	}
	if err := s.setReported(ctx, rep, m.SenderID); err != nil {
		return err
	}
	rep.Content = append(rep.Content, dao.ReportedText{Author: dao.ReportAuthorReported, Text: m.Text, CreatedAt: m.CreatedAt})
	return nil
}

// copyUser copies the reported person's newest messages to the caller. The two must share a connection of any status,
// or the caller must have blocked them.
func (s *reportService) copyUser(ctx context.Context, rep *dao.ContentReport) error {
	c, err := s.connections.ByPair(ctx, rep.ReporterID, rep.TargetID)
	if err != nil && !apperrors.IsNotFound(err) {
		return err
	}
	if err != nil {
		blocked, berr := s.blocks.Exists(ctx, rep.ReporterID, rep.TargetID)
		if berr != nil {
			return berr
		}
		if !blocked {
			return apperrors.ErrRepoNotFound
		}
	}
	if err := s.setReported(ctx, rep, rep.TargetID); err != nil {
		return err
	}
	if c == nil {
		return nil
	}
	msgs, err := s.dms.List(ctx, c.PairKey, 0, 0, constants.MaxDMPageLimit)
	if err != nil {
		return err
	}
	theirs := []dao.ReportedText{}
	for i := range msgs {
		if msgs[i].SenderID == rep.TargetID && len(theirs) < constants.MaxReportedMessages {
			theirs = append(theirs, dao.ReportedText{Author: dao.ReportAuthorReported, Text: msgs[i].Text, CreatedAt: msgs[i].CreatedAt})
		}
	}
	for i := len(theirs) - 1; i >= 0; i-- {
		rep.Content = append(rep.Content, theirs[i])
	}
	return nil
}

func (s *reportService) setReported(ctx context.Context, rep *dao.ContentReport, userID string) error {
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return err
	}
	rep.ReportedUserID, rep.ReportedName = u.ID, u.DisplayName
	return nil
}

// alert emails support that a report arrived. It never carries the reported text, the note or who is involved, and a
// failure never loses the report, which is already saved.
func (s *reportService) alert(ctx context.Context, rep *dao.ContentReport) {
	if s.cfg.SupportEmail == "" {
		s.log.Warn(ctx, "report saved, no support email configured", map[string]any{"reportId": rep.ID})
		return
	}
	subject, text, html := smtp.ReportEmail(rep.Kind, rep.Reason, rep.ID, rep.CreatedAt.Format(time.RFC1123))
	if err := s.mailer.Send(ctx, s.cfg.SupportEmail, subject, text, html); err != nil {
		s.log.Error(ctx, "report email failed", map[string]any{"reportId": rep.ID, "err": err.Error()})
	}
}
