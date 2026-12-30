# IReportService (`report-service.go`)

Reports of AI replies, voice replies, friends' messages and people. Read by hand in MongoDB (`docs/moderation-runbook.md`); there is no endpoint that returns them.

## Rules
- The client names a target and never sends the reported text, so a report can't be made up. The service copies it after checking the caller could already see it; everything else is one 404.
- The copy exists because blocking, unfriending or deleting a chat erases the original. A person's report copies only their messages to the reporter, never the reporter's own.
- A voice reply's copy has no question: the worker empties `messages` when it settles a command. The habit list is never copied.
- The alert email carries kind, reason and id only. No text, note, names or user ids: email is outside the database's access rules. A failed email is logged and the report stays.
- A person can still be reported after being blocked (no messages left to copy by then).

## Gotchas
- `SUPPORT_EMAIL` set to empty turns alerts off, not reports.
