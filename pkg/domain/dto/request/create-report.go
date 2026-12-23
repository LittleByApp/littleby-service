package request

import (
	"strings"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	"github.com/BloomHealthApp/bloom-health-service/pkg/constants"
	"github.com/BloomHealthApp/bloom-health-service/pkg/enums/reportkind"
	"github.com/BloomHealthApp/bloom-health-service/pkg/enums/reportreason"
	apperrors "github.com/BloomHealthApp/bloom-health-service/pkg/errors"
)

// CreateReportReq is POST /reports. It names what is reported; the server copies the reported text itself.
type CreateReportReq struct {
	Kind     string `json:"kind"`
	TargetID string `json:"targetId"`
	Reason   string `json:"reason"`
	Note     string `json:"note"`
}

const maxTargetIDChars = 100

func oneOf(values []string) func(v any) bool {
	return func(v any) bool {
		for _, x := range values {
			if v.(string) == x {
				return true
			}
		}
		return false
	}
}

func (r *CreateReportReq) Validate() apperrors.IHttpError {
	r.Note = strings.TrimSpace(r.Note)
	return toHTTPError(validation.ValidateStruct(r,
		validation.Field(&r.Kind, rule("kind must be one of "+strings.Join(reportkind.Values(), ", "), oneOf(reportkind.Values()))),
		validation.Field(&r.TargetID, rule("targetId is required", func(v any) bool {
			return v.(string) != "" && len(v.(string)) <= maxTargetIDChars
		})),
		validation.Field(&r.Reason, rule("reason must be one of "+strings.Join(reportreason.Values(), ", "), oneOf(reportreason.Values()))),
		validation.Field(&r.Note, rule("note must be at most 500 characters", func(v any) bool {
			return len([]rune(v.(string))) <= constants.MaxReportNoteChars
		}))))
}
