package httpserver_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/BloomHealthApp/bloom-health-service/pkg/constants"
	"github.com/BloomHealthApp/bloom-health-service/pkg/domain/models/dao"
	"github.com/BloomHealthApp/bloom-health-service/pkg/infrastructure/mongorepo/memory"
)

const supportInbox = "support@example.com"

func (e *env) reports() []dao.ContentReport { return memory.ReportsForTest(e.repos.Reports) }

func (e *env) report(tok, kind, target string) (int, map[string]any) {
	e.t.Helper()
	return e.do("POST", "/v1/reports", tok, map[string]any{"kind": kind, "targetId": target, "reason": "harassment", "note": "please look " + secretText})
}

func TestBlockingEndsTheFriendshipAndKeepsThemOut(t *testing.T) {
	e := setup(t)
	anu, _ := e.login("anu@example.com")
	other, _ := e.login("other-owner@example.com")
	anuID, otherID := e.meID(anu), e.meID(other)
	anuCode, otherCode := e.linkCode(anu), e.linkCode(other)

	st, _ := e.do("PUT", "/v1/blocks/"+otherID, anu, nil)
	require.Equal(t, 404, st, "no connection, so an id can't be probed")
	st, _ = e.do("PUT", "/v1/blocks/"+anuID, anu, nil)
	require.Equal(t, 404, st, "not yourself")

	e.befriend(anu, other)
	st, _ = e.sendDM(other, anuID, "hi")
	require.Equal(t, 201, st)
	st, body := e.do("PUT", "/v1/blocks/"+otherID, anu, nil)
	require.Equal(t, 204, st, body)
	st, _ = e.do("PUT", "/v1/blocks/"+otherID, anu, nil)
	require.Equal(t, 204, st, "blocking again is fine")

	_, blocked := e.do("GET", "/v1/blocks", anu, nil)
	require.Len(t, list(blocked, "items"), 1)
	item := list(blocked, "items")[0].(map[string]any)
	require.Equal(t, []string{"blockedAt", "profile"}, keys(item))
	require.Equal(t, []string{"avatar", "displayName", "id"}, keys(item["profile"].(map[string]any)))
	_, none := e.do("GET", "/v1/blocks", other, nil)
	require.Empty(t, list(none, "items"), "the blocked person isn't told")

	// Every way back to the other person is closed, in both directions, and looks like a dead link.
	unknownSt, unknown := e.do("GET", "/v1/profiles/by-link/AAAAAAAAAAAA", other, nil)
	for _, c := range []struct{ tok, code string }{{other, anuCode}, {anu, otherCode}} {
		st, view := e.do("GET", "/v1/profiles/by-link/"+c.code, c.tok, nil)
		require.Equal(t, unknownSt, st)
		require.Equal(t, unknown, view)
		st, ask := e.do("POST", "/v1/connections", c.tok, map[string]any{"code": c.code})
		require.Equal(t, unknownSt, st)
		require.Equal(t, unknown, ask)
	}
	st, _ = e.sendDM(other, anuID, "still there?")
	require.Equal(t, 404, st)
	st, _ = e.do("POST", "/v1/friends/"+anuID+"/cheers", other, map[string]any{"kind": "proud"})
	require.Equal(t, 404, st)
	st, _ = e.do("GET", "/v1/profiles/"+anuID, other, nil)
	require.Equal(t, 404, st)
	msgs, err := e.repos.DMs.List(context.Background(), dao.PairKey(anuID, otherID), 0, 0, 10)
	require.NoError(t, err)
	require.Empty(t, msgs, "the chat is deleted")

	st, _ = e.do("DELETE", "/v1/blocks/"+otherID, anu, nil)
	require.Equal(t, 204, st)
	st, view := e.do("GET", "/v1/profiles/by-link/"+anuCode, other, nil)
	require.Equal(t, 200, st)
	require.Equal(t, "none", view["relation"], "unblocking doesn't restore the friendship")
	st, _ = e.do("POST", "/v1/connections", other, map[string]any{"code": anuCode})
	require.Equal(t, 201, st)
}

func TestBlockingARequestRemovesIt(t *testing.T) {
	e := setup(t)
	anu, _ := e.login("anu@example.com")
	other, _ := e.login("other-owner@example.com")
	otherID := e.meID(other)
	st, sent := e.do("POST", "/v1/connections", other, map[string]any{"code": e.linkCode(anu)})
	require.Equal(t, 201, st)
	st, _ = e.do("PUT", "/v1/blocks/"+otherID, anu, nil)
	require.Equal(t, 204, st)
	_, l := e.do("GET", "/v1/connections", anu, nil)
	require.Empty(t, list(l, "incoming"))
	st, _ = e.do("POST", "/v1/connections/"+sent["connectionId"].(string)+"/accept", anu, nil)
	require.Equal(t, 404, st)
}

func TestReportsCopyOnlyWhatTheReporterCouldSee(t *testing.T) {
	e := setup(t)
	e.cfg.SupportEmail = supportInbox
	anu, _ := e.login("anu@example.com")
	other, _ := e.login("other-owner@example.com")
	stranger, _ := e.login("other-viewer@example.com")
	anuID, otherID := e.meID(anu), e.meID(other)
	e.befriend(anu, other)

	dmID := uuid.NewString()
	st, _ := e.do("POST", "/v1/dm/"+anuID+"/messages", other, map[string]any{"id": dmID, "text": secretText})
	require.Equal(t, 201, st)
	sid := e.newChat(anu)
	_, turn := e.do("POST", "/v1/chat/sessions/"+sid+"/messages", anu, map[string]any{"content": "question " + secretText})
	aiID := turn["assistantMessage"].(map[string]any)["id"].(string)
	questionID := turn["userMessage"].(map[string]any)["id"].(string)
	st, _ = e.report(anu, "ai_message", aiID)
	require.Equal(t, 404, st, "not answered yet")
	e.settle(sid, aiID, "succeeded", "answer "+secretText)
	cmdID := e.submit(anu)
	e.work(cmdID, func(c *dao.AssistantCommand) {
		c.Status, c.Content, c.ToolCalls = "succeeded", "bad reply", []dao.AssistantToolCall{call("create_habit", `{"title":"x"}`)}
		c.Messages, c.ToolsJSON = nil, "" // the worker empties these when it settles a command
	})

	for name, c := range map[string]struct{ tok, kind, target string }{
		"someone else's AI chat":      {other, "ai_message", aiID},
		"your own question":           {anu, "ai_message", questionID},
		"someone else's command":      {other, "assistant_command", cmdID},
		"a chat you aren't in":        {stranger, "direct_message", dmID},
		"your own message":            {other, "direct_message", dmID},
		"a stranger":                  {stranger, "user", anuID},
		"something that isn't there":  {anu, "direct_message", "nope"},
		"a person that doesn't exist": {anu, "user", "nope"},
	} {
		st, body := e.report(c.tok, c.kind, c.target)
		require.Equal(t, 404, st, "%s: %v", name, body)
	}
	require.Empty(t, e.reports())

	e.mail.Messages = nil
	for _, c := range []struct{ kind, target string }{{"ai_message", aiID}, {"assistant_command", cmdID}, {"direct_message", dmID}, {"user", otherID}} {
		st, body := e.report(anu, c.kind, c.target)
		require.Equal(t, 201, st, body)
		require.Equal(t, []string{"id"}, keys(body))
	}
	got := e.reports()
	require.Len(t, got, 4)
	require.Equal(t, []string{"question " + secretText, "answer " + secretText}, []string{got[0].Content[0].Text, got[0].Content[1].Text})
	require.Empty(t, got[0].ReportedUserID, "no person is behind an AI reply")
	require.Len(t, got[1].Content, 1)
	require.Equal(t, "bad reply\ncreate_habit {\"title\":\"x\"}", got[1].Content[0].Text)
	require.NotContains(t, fmt.Sprint(got[1]), "h-read", "the habit list isn't copied")
	require.Equal(t, secretText, got[2].Content[0].Text)
	require.Equal(t, otherID, got[2].ReportedUserID)
	require.Equal(t, secretText, got[3].Content[0].Text)

	// The alert says that a report arrived, never what was said or by whom.
	require.Len(t, e.mail.Messages, 4)
	for i, m := range e.mail.Messages {
		require.Equal(t, supportInbox, m.To)
		require.Contains(t, m.Body, got[i].ID)
		for _, private := range []string{secretText, "bad reply", anuID, otherID, "Other", "Anu"} {
			require.NotContains(t, m.Subject+m.Body+m.HTML, private)
		}
	}

	// The report keeps its copy after the block deletes the chat, and the blocked person can still be reported.
	st, _ = e.do("PUT", "/v1/blocks/"+otherID, anu, nil)
	require.Equal(t, 204, st)
	require.Equal(t, secretText, e.reports()[2].Content[0].Text)
	st, _ = e.report(anu, "user", otherID)
	require.Equal(t, 201, st)
}

func TestReportValidation(t *testing.T) {
	e := setup(t)
	anu, _ := e.login("anu@example.com")
	long := make([]rune, constants.MaxReportNoteChars+1)
	for i := range long {
		long[i] = 'é'
	}
	for _, body := range []map[string]any{
		{"kind": "habit", "targetId": "x", "reason": "spam"},
		{"kind": "user", "targetId": "", "reason": "spam"},
		{"kind": "user", "targetId": "x", "reason": "because"},
		{"kind": "user", "targetId": "x", "reason": "spam", "note": string(long)},
		{"kind": "user", "targetId": "x", "reason": "spam", "content": "made up"},
	} {
		st, resp := e.do("POST", "/v1/reports", anu, body)
		require.Equal(t, 400, st, "%v", resp)
	}
}

func TestASuspendedAccountCantReachPeopleButKeepsItsHabits(t *testing.T) {
	e := setup(t)
	anu, _ := e.login("anu@example.com")
	other, _ := e.login("other-owner@example.com")
	anuID, otherID := e.meID(anu), e.meID(other)
	otherCode := e.linkCode(other)
	e.befriend(anu, other)

	ctx := context.Background()
	u, err := e.repos.Users.ByID(ctx, otherID)
	require.NoError(t, err)
	now := time.Now()
	u.SuspendedAt = &now
	require.NoError(t, e.repos.Users.Save(ctx, u))

	for _, c := range []struct {
		method, path string
		body         map[string]any
	}{
		{"POST", "/v1/dm/" + anuID + "/messages", map[string]any{"id": uuid.NewString(), "text": "hi"}},
		{"POST", "/v1/friends/" + anuID + "/cheers", map[string]any{"kind": "proud"}},
		{"POST", "/v1/challenges", map[string]any{"friendId": anuID, "days": 7, "habitId": "default-no-sugar"}},
		{"POST", "/v1/challenges/x/accept", map[string]any{"habitId": "default-no-sugar"}},
		{"POST", "/v1/connections", map[string]any{"code": e.linkCode(anu)}},
		{"POST", "/v1/connections/x/accept", nil},
	} {
		st, body := e.do(c.method, c.path, other, c.body)
		require.Equal(t, 403, st, "%s %v", c.path, body)
		require.Equal(t, "account_suspended", errCode(body), c.path)
	}
	st, _ := e.do("GET", "/v1/habits", other, nil)
	require.Equal(t, 200, st, "their own data still works")

	_, l := e.do("GET", "/v1/connections", anu, nil)
	require.Empty(t, list(l, "friends"), "friends no longer see them")
	st, _ = e.do("GET", "/v1/profiles/by-link/"+otherCode, anu, nil)
	require.Equal(t, 404, st)
	st, _ = e.sendDM(anu, otherID, "hello?")
	require.Equal(t, 404, st)

	// Saving their own profile must not lift the suspension.
	st, _ = e.do("PATCH", "/v1/me", other, map[string]any{"displayName": "New name"})
	require.Equal(t, 200, st)
	st, _ = e.sendDM(other, anuID, "hi")
	require.Equal(t, 403, st)
}

func TestTermsAreAcceptedAtSignUpOrLater(t *testing.T) {
	e := setup(t)
	e.relaxLimits()
	sign := func(email, phone string, extra map[string]any) (int, map[string]any) {
		e.mail.Messages = nil
		body := map[string]any{"name": "Riya", "phone": phone, "email": email}
		for k, v := range extra {
			body[k] = v
		}
		st, resp := e.do("POST", "/v1/auth/signup/request", "", body)
		if st != 202 {
			return st, resp
		}
		return e.do("POST", "/v1/auth/otp/verify", "", map[string]any{"challengeId": resp["challengeId"], "code": codeRe.FindString(e.mail.Messages[0].Body)})
	}

	st, _ := sign("no@example.com", "9876500001", map[string]any{"acceptTerms": false})
	require.Equal(t, 400, st, "declining isn't a sign-up")

	st, body := sign("yes@example.com", "9876500002", map[string]any{"acceptTerms": true})
	require.Equal(t, 200, st, body)
	require.Equal(t, true, body["user"].(map[string]any)["termsAccepted"])

	// An app version from before the checkbox still signs up, and is asked later.
	st, body = sign("old-app@example.com", "9876500003", nil)
	require.Equal(t, 200, st, body)
	require.Equal(t, false, body["user"].(map[string]any)["termsAccepted"])
	tok := body["accessToken"].(string)
	st, me := e.do("POST", "/v1/me/accept-terms", tok, nil)
	require.Equal(t, 200, st, me)
	require.Equal(t, true, me["termsAccepted"])
	u, err := e.repos.Users.ByID(context.Background(), me["id"].(string))
	require.NoError(t, err)
	first := *u.TermsAcceptedAt
	e.clock.SetOffset(time.Minute)
	st, _ = e.do("POST", "/v1/me/accept-terms", tok, nil)
	require.Equal(t, 200, st)
	u, err = e.repos.Users.ByID(context.Background(), u.ID)
	require.NoError(t, err)
	require.Equal(t, first, *u.TermsAcceptedAt, "the first acceptance is kept")
}

func TestErasingAnAccountRemovesItsBlocksAndReports(t *testing.T) {
	e := setup(t)
	anu, _ := e.login("anu@example.com")
	other, _ := e.login("other-owner@example.com")
	anuID, otherID := e.meID(anu), e.meID(other)
	ctx := context.Background()
	for name, gone := range map[string]string{"blocker and reporter": anuID, "blocked and reported": otherID} {
		require.NoError(t, e.repos.Blocks.Create(ctx, &dao.Block{ID: "b", BlockerID: anuID, BlockedID: otherID}))
		require.NoError(t, e.repos.Reports.Insert(ctx, &dao.ContentReport{ID: "r", ReporterID: anuID, ReportedUserID: otherID}))
		u, err := e.repos.Users.ByID(ctx, gone)
		require.NoError(t, err)
		require.NoError(t, e.repos.Accounts.EraseUser(ctx, u))
		blocked, err := e.repos.Blocks.Between(ctx, anuID, otherID)
		require.NoError(t, err)
		require.False(t, blocked, name)
		require.Empty(t, e.reports(), name)
	}
}

func TestTermsPage(t *testing.T) {
	e := setup(t)
	resp, body := raw(t, e, "GET", "/terms", "", "")
	require.Equal(t, 200, resp.StatusCode)
	require.Equal(t, "text/html; charset=utf-8", resp.Header.Get("Content-Type"))
	require.Contains(t, body, "<title>LittleBy terms of use</title>")
	require.Contains(t, body, "<h2>What isn&#39;t allowed</h2>")
	require.NotContains(t, body, "<script")
}
