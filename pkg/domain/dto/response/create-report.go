package response

// ReportResponse is POST /reports. The id lets a user refer to the report when they write to support.
type ReportResponse struct {
	ID string `json:"id"`
}
