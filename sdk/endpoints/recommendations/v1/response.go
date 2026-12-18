package v1

import "time"

// SubjectKind is the kind of resource a recommendation is about.
// Today both kinds are data sources. New kinds can appear.
type SubjectKind string

const (
	SubjectKindAgent  SubjectKind = "Agent"
	SubjectKindDirect SubjectKind = "Direct"
)

// IssueFamily is the kind of problem a recommendation is about.
// New families can appear.
type IssueFamily string

// IssueFamilyNoData means an SLO stopped receiving data.
const IssueFamilyNoData IssueFamily = "no_data"

type ListResponse struct {
	Data []Recommendation `json:"data"`
	// NextPageToken is empty on the last page.
	NextPageToken string `json:"nextPageToken,omitempty"`
}

// Recommendation lists the actions recommended for one subject.
// It holds only the actions the caller can view, and at least one.
type Recommendation struct {
	ID          string      `json:"id"`
	IssueFamily IssueFamily `json:"issueFamily"`
	Subject     Subject     `json:"subject"`
	// CompletedAt is when the recommendation was made.
	CompletedAt time.Time `json:"completedAt"`
	Actions     []Action  `json:"actions"`
}

// Subject is the resource a recommendation is about.
type Subject struct {
	Kind    SubjectKind `json:"kind"`
	Project string      `json:"project"`
	Name    string      `json:"name"`
}

// Action is one recommended action.
type Action struct {
	// Kind is the kind of action, for example check_source_credentials.
	// New kinds can appear.
	Kind string `json:"kind"`
	// Reason is why the action is recommended.
	Reason string `json:"reason"`
	// Description says what to do. It is empty when only the kind of action is known.
	Description string `json:"description,omitempty"`
	// SLOs are the SLOs the action is about. Reason and Description refer to them.
	SLOs []SLOReference `json:"slos"`
}

// SLOReference identifies an SLO by its project and name.
type SLOReference struct {
	Project string `json:"project"`
	Name    string `json:"name"`
}
