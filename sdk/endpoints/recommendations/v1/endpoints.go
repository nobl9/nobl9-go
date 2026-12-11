package v1

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"time"

	"github.com/pkg/errors"

	endpointsHelpers "github.com/nobl9/nobl9-go/internal/endpoints"
)

const apiPath = "recommendations/v1"

//go:generate ../../../../bin/ifacemaker -y " " -f ./*.go -s endpoints -i Endpoints -o endpoints_interface.go -p "$GOPACKAGE"

func NewEndpoints(client endpointsHelpers.Client) Endpoints {
	return endpoints{client: client}
}

type endpoints struct {
	client endpointsHelpers.Client
}

// List returns one page of recommendations, newest first.
// A page can hold fewer recommendations than [ListRequest.PageSize], even none,
// when the caller cannot view some of them. Only an empty
// [ListResponse.NextPageToken] means there are no more pages.
func (e endpoints) List(ctx context.Context, request ListRequest) (response ListResponse, err error) {
	req, err := e.client.CreateRequest(ctx, http.MethodGet, apiPath, nil, request.queryValues(), nil)
	if err != nil {
		return response, err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return response, err
	}
	defer func() { _ = resp.Body.Close() }()

	if err = json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return response, errors.Wrap(err, "failed to decode response body")
	}
	return response, nil
}

// Get returns the recommendation with the given ID.
// It returns a 404 error when the recommendation does not exist,
// or when the caller cannot view its data source or any of its actions.
func (e endpoints) Get(ctx context.Context, id string) (response Recommendation, err error) {
	// An empty ID would request the list, and "." or ".." would leave the API path.
	if id == "" || id == "." || id == ".." {
		return response, errors.Errorf("invalid recommendation ID %q", id)
	}
	req, err := e.client.CreateRequest(
		ctx,
		http.MethodGet,
		path.Join(apiPath, url.PathEscape(id)),
		nil,
		nil,
		nil,
	)
	if err != nil {
		return response, err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return response, err
	}
	defer func() { _ = resp.Body.Close() }()

	if err = json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return response, errors.Wrap(err, "failed to decode response body")
	}
	return response, nil
}

func (r ListRequest) queryValues() url.Values {
	q := url.Values{}
	setIfNotEmpty := func(key, value string) {
		if value != "" {
			q.Set(key, value)
		}
	}
	setIfNotEmpty("subjectKind", string(r.SubjectKind))
	setIfNotEmpty("subjectProject", r.SubjectProject)
	setIfNotEmpty("subjectName", r.SubjectName)
	setIfNotEmpty("issueFamily", string(r.IssueFamily))
	if !r.From.IsZero() {
		q.Set("from", r.From.UTC().Format(time.RFC3339Nano))
	}
	if !r.To.IsZero() {
		q.Set("to", r.To.UTC().Format(time.RFC3339Nano))
	}
	if r.PageSize > 0 {
		q.Set("pageSize", strconv.Itoa(r.PageSize))
	}
	setIfNotEmpty("pageToken", r.PageToken)
	return q
}
