//go:build e2e_test

package tests

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nobl9/nobl9-go/sdk"
	recommendationsV1 "github.com/nobl9/nobl9-go/sdk/endpoints/recommendations/v1"
)

func Test_Recommendations_V1_List(t *testing.T) {
	t.Parallel()

	const pageSize = 5
	response, err := client.Recommendations().V1().List(
		t.Context(),
		recommendationsV1.ListRequest{PageSize: pageSize},
	)
	require.NoError(t, err)
	assert.LessOrEqual(t, len(response.Data), pageSize)
	for _, recommendation := range response.Data {
		assert.NotEmpty(t, recommendation.ID)
		assert.NotEmpty(t, recommendation.Subject.Name)
		assert.NotEmpty(t, recommendation.Actions)

		got, err := client.Recommendations().V1().Get(t.Context(), recommendation.ID)
		require.NoError(t, err)
		assert.Equal(t, recommendation, got)
	}
}

func Test_Recommendations_V1_List_LatestForSubject(t *testing.T) {
	t.Parallel()

	newest := getNewestRecommendation(t)
	subject := newest.Subject

	response, err := client.Recommendations().V1().List(t.Context(), recommendationsV1.ListRequest{
		SubjectKind:    subject.Kind,
		SubjectProject: subject.Project,
		SubjectName:    subject.Name,
		IssueFamily:    newest.IssueFamily,
		PageSize:       1,
	})
	require.NoError(t, err)
	require.Len(t, response.Data, 1)
	assert.Equal(t, newest, response.Data[0])
}

func Test_Recommendations_V1_List_Filters(t *testing.T) {
	t.Parallel()

	newest := getNewestRecommendation(t)
	tests := map[string]struct {
		request recommendationsV1.ListRequest
		matches func(recommendationsV1.Recommendation) bool
	}{
		"subjectKind": {
			request: recommendationsV1.ListRequest{SubjectKind: newest.Subject.Kind},
			matches: func(r recommendationsV1.Recommendation) bool { return r.Subject.Kind == newest.Subject.Kind },
		},
		"subjectProject": {
			request: recommendationsV1.ListRequest{SubjectProject: newest.Subject.Project},
			matches: func(r recommendationsV1.Recommendation) bool { return r.Subject.Project == newest.Subject.Project },
		},
		"subjectName": {
			request: recommendationsV1.ListRequest{SubjectName: newest.Subject.Name},
			matches: func(r recommendationsV1.Recommendation) bool { return r.Subject.Name == newest.Subject.Name },
		},
		"issueFamily": {
			request: recommendationsV1.ListRequest{IssueFamily: newest.IssueFamily},
			matches: func(r recommendationsV1.Recommendation) bool { return r.IssueFamily == newest.IssueFamily },
		},
		"from": {
			request: recommendationsV1.ListRequest{From: newest.CompletedAt},
			matches: func(r recommendationsV1.Recommendation) bool { return !r.CompletedAt.Before(newest.CompletedAt) },
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			test.request.PageSize = 100
			response, err := client.Recommendations().V1().List(t.Context(), test.request)
			require.NoError(t, err)
			// The newest recommendation matches every filter, so it comes first.
			require.NotEmpty(t, response.Data)
			assert.Equal(t, newest.ID, response.Data[0].ID)
			for _, recommendation := range response.Data {
				assert.True(t, test.matches(recommendation), "recommendation %s does not match the filter", recommendation.ID)
			}
		})
	}
}

func Test_Recommendations_V1_List_To(t *testing.T) {
	t.Parallel()

	newest := getNewestRecommendation(t)
	response, err := client.Recommendations().V1().List(t.Context(), recommendationsV1.ListRequest{
		To:       newest.CompletedAt,
		PageSize: 100,
	})
	require.NoError(t, err)
	for _, recommendation := range response.Data {
		assert.NotEqual(t, newest.ID, recommendation.ID)
		assert.True(t, recommendation.CompletedAt.Before(newest.CompletedAt),
			"recommendation %s was made at %s, not before %s", recommendation.ID, recommendation.CompletedAt, newest.CompletedAt)
	}
}

func Test_Recommendations_V1_List_Pages(t *testing.T) {
	t.Parallel()

	const pages = 3
	onePage, err := client.Recommendations().V1().List(t.Context(), recommendationsV1.ListRequest{PageSize: pages})
	require.NoError(t, err)

	var paged []recommendationsV1.Recommendation
	request := recommendationsV1.ListRequest{PageSize: 1}
	for range pages {
		response, err := client.Recommendations().V1().List(t.Context(), request)
		require.NoError(t, err)
		assert.LessOrEqual(t, len(response.Data), 1)
		paged = append(paged, response.Data...)
		if response.NextPageToken == "" {
			break
		}
		request.PageToken = response.NextPageToken
	}
	assert.Equal(t, onePage.Data, paged)
}

func Test_Recommendations_V1_List_InvalidRequest(t *testing.T) {
	t.Parallel()

	now := time.Now()
	tests := map[string]recommendationsV1.ListRequest{
		"pageSize above 100": {PageSize: 101},
		"to before from":     {From: now, To: now.Add(-time.Hour)},
		"invalid pageToken":  {PageToken: "not-a-token"},
	}
	for name, request := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := client.Recommendations().V1().List(t.Context(), request)
			var httpErr *sdk.HTTPError
			require.True(t, errors.As(err, &httpErr), "expected %T, got: %v", httpErr, err)
			assert.Equal(t, http.StatusBadRequest, httpErr.StatusCode)
		})
	}
}

// getNewestRecommendation returns the newest recommendation,
// and skips the test when the organization has none.
func getNewestRecommendation(t *testing.T) recommendationsV1.Recommendation {
	t.Helper()
	response, err := client.Recommendations().V1().List(t.Context(), recommendationsV1.ListRequest{PageSize: 1})
	require.NoError(t, err)
	if len(response.Data) == 0 {
		t.Skip("the organization has no recommendations")
	}
	return response.Data[0]
}

func Test_Recommendations_V1_Get_NotFound(t *testing.T) {
	t.Parallel()

	_, err := client.Recommendations().V1().Get(t.Context(), "00000000-0000-4000-8000-000000000000")
	var httpErr *sdk.HTTPError
	require.True(t, errors.As(err, &httpErr), "expected %T, got: %v", httpErr, err)
	assert.Equal(t, http.StatusNotFound, httpErr.StatusCode)
}

func Test_Recommendations_V1_Get_InvalidID(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"", ".", ".."} {
		_, err := client.Recommendations().V1().Get(t.Context(), id)
		var httpErr *sdk.HTTPError
		require.Error(t, err, "ID %q", id)
		assert.False(t, errors.As(err, &httpErr), "ID %q must fail before a request is sent, got: %v", id, err)
	}
}
