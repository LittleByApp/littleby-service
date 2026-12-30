# Safety: blocks, reports, terms

Handlers: `blocks.go`, `create-report.go`, `accept-terms.go`, and the public `get-terms.go` (`GET /terms`, outside `/v1`). Services: `IConnectionService` (blocks), `IReportService`, `IUserService.AcceptTerms`.

- Google Play's user-generated content policy needs all of these: terms accepted before a user can message anyone, reporting, blocking, and acting on reports. Don't remove one without the others.
- `termsAccepted: false` doesn't block any route, because app versions from before the gate would stop working. The app asks. Once those versions are gone, enforcing it for friends writes would be safer.
- `assets/terms.md` is a copy of the app's `docs/terms.md`, generated from the app's `src/lib/terms.ts`, like the privacy policy.
