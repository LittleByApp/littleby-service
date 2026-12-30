# Handling reports

Users report AI replies, friends' messages and people in the app (`POST /v1/reports`). Each report is a document in MongoDB's `contentReports`, and `mail.supportEmail` gets an alert with its id. Aim to look at a report the day it arrives.

The documents hold private messages. Read only what a report needs, never paste the text into email, chat or tickets, and don't tell the reported person who reported them.

## 1. Open the report

```js
db.contentReports.findOne({ _id: "<report id>" })
db.contentReports.find({ status: "open" }).sort({ createdAt: 1 })   // everything waiting
```

| Field | Meaning |
|---|---|
| `kind` | `ai_message`, `assistant_command`, `direct_message` or `user` |
| `reason`, `note` | what the reporter chose and wrote |
| `content` | the copied text, oldest first; `author` is `reporter`, `reported` or `ai` |
| `reportedUserId`, `reportedName` | the person behind it; missing for AI replies |

See whether others reported the same person:

```js
db.contentReports.find({ reportedUserId: "<user id>" }, { reason: 1, kind: 1, status: 1, createdAt: 1 })
```

## 2. Decide

- **Someone may be in danger, or a child is being sexualised or exploited:** act first. Suspend the account, keep the report (step 4), and contact the police or your local cybercrime reporting service.
- **It breaks the terms** (`docs/terms.md` in the app, "What isn't allowed"): suspend the account.
- **An AI reply was harmful:** no person to act on. Add a made-up example like it to the worker's safety check cases, then tighten the check or the system prompt.
- **Nothing wrong:** close it.

## 3. Suspend or restore an account

```js
db.users.updateOne({ _id: "<user id>" }, { $set: { suspendedAt: new Date() } })
db.users.updateOne({ _id: "<user id>" }, { $unset: { suspendedAt: "" } })   // restore
```

It applies from their next request. They disappear from friends' lists, chats and profile links, and can't send requests, messages, cheers or challenges. Their own habits still work.

Read the user back a minute later and check `suspendedAt` is still there: saving a profile at the same moment writes the whole document and can undo it.

## 4. Close the report

```js
db.contentReports.updateOne({ _id: "<report id>" }, { $set: { status: "closed" } })
```

Reports are deleted 90 days after they were made, or when either account is erased. To keep one the law requires you to keep, move `expiresAt` further out. Erasing an account still deletes it, so export it first.
