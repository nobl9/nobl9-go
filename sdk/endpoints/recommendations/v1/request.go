package v1

import "time"

// ListRequest filters the recommendations returned by [Endpoints.List].
// Every field is optional.
//
// To get the latest recommendation for a data source, set SubjectKind,
// SubjectProject and SubjectName, and set PageSize to 1.
type ListRequest struct {
	// SubjectKind is the kind of the data source.
	SubjectKind SubjectKind
	// SubjectProject is the project of the data source.
	SubjectProject string
	// SubjectName is the name of the data source.
	SubjectName string
	// IssueFamily returns only recommendations for this kind of problem.
	IssueFamily IssueFamily
	// From returns recommendations made at or after this time.
	From time.Time
	// To returns recommendations made before this time. It must be after From.
	To time.Time
	// PageSize is the maximum number of recommendations on a page.
	// The server defaults to 50 and accepts 1 to 100.
	PageSize int
	// PageToken is the [ListResponse.NextPageToken] of the previous page.
	// Send it with the same filters as the previous request.
	PageToken string
}
