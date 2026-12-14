// Package v1 provides access to the Nobl9 recommendations API.
//
// A recommendation lists the actions Nobl9 recommends after it detects a problem,
// such as SLOs that stopped receiving data. Each recommendation is about a subject,
// the resource with the problem. Today every subject is a data source,
// other kinds of subjects and problems will follow.
// The API returns only the recommendations and actions the caller can view.
package v1
