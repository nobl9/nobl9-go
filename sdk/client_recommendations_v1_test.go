package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	recommendationsV1 "github.com/nobl9/nobl9-go/sdk/endpoints/recommendations/v1"
)

func TestClient_Recommendations_V1_List(t *testing.T) {
	expected := recommendationsV1.ListResponse{
		Data:          []recommendationsV1.Recommendation{testRecommendation()},
		NextPageToken: "next-page",
	}

	tests := map[string]struct {
		request       recommendationsV1.ListRequest
		expectedQuery url.Values
	}{
		"no filters": {
			request:       recommendationsV1.ListRequest{},
			expectedQuery: url.Values{},
		},
		"every filter": {
			request: recommendationsV1.ListRequest{
				SubjectKind:    recommendationsV1.SubjectKindDirect,
				SubjectProject: "payments",
				SubjectName:    "prometheus",
				IssueFamily:    recommendationsV1.IssueFamilyNoData,
				From:           time.Date(2026, 11, 30, 1, 0, 0, 0, time.FixedZone("CET", 3600)),
				To:             time.Date(2026, 12, 1, 0, 0, 0, 500, time.UTC),
				PageSize:       1,
				PageToken:      "token",
			},
			expectedQuery: url.Values{
				"subjectKind":    {"Direct"},
				"subjectProject": {"payments"},
				"subjectName":    {"prometheus"},
				"issueFamily":    {"no_data"},
				"from":           {"2026-11-30T00:00:00Z"},
				"to":             {"2026-12-01T00:00:00.0000005Z"},
				"pageSize":       {"1"},
				"pageToken":      {"token"},
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			client, srv := prepareTestClient(t, endpointConfig{
				Path: "api/recommendations/v1",
				ResponseFunc: func(t *testing.T, w http.ResponseWriter) {
					require.NoError(t, json.NewEncoder(w).Encode(expected))
				},
				TestRequestFunc: func(t *testing.T, r *http.Request) {
					assert.Equal(t, http.MethodGet, r.Method)
					assert.Equal(t, test.expectedQuery, r.URL.Query())
				},
			})
			defer srv.Close()

			response, err := client.Recommendations().V1().List(context.Background(), test.request)
			require.NoError(t, err)
			assert.Equal(t, expected, response)
		})
	}
}

func TestClient_Recommendations_V1_Get(t *testing.T) {
	expected := testRecommendation()

	client, srv := prepareTestClient(t, endpointConfig{
		Path: "api/recommendations/v1/" + expected.ID,
		ResponseFunc: func(t *testing.T, w http.ResponseWriter) {
			require.NoError(t, json.NewEncoder(w).Encode(expected))
		},
		TestRequestFunc: func(t *testing.T, r *http.Request) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Empty(t, r.URL.RawQuery)
		},
	})
	defer srv.Close()

	response, err := client.Recommendations().V1().Get(context.Background(), expected.ID)
	require.NoError(t, err)
	assert.Equal(t, expected, response)
}

func TestClient_Recommendations_V1_Get_ReturnsAPIErrors(t *testing.T) {
	const id = "6f0b5c3e-4d1a-4a7e-9a59-2f1f0f3b7c11"
	client, srv := prepareTestClient(t, endpointConfig{
		Path: "api/recommendations/v1/" + id,
		ResponseFunc: func(t *testing.T, w http.ResponseWriter) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			require.NoError(t, json.NewEncoder(w).Encode(APIErrors{
				Errors: []APIError{{Title: "recommendation not found"}},
			}))
		},
	})
	defer srv.Close()

	_, err := client.Recommendations().V1().Get(context.Background(), id)
	require.Error(t, err)

	var httpErr *HTTPError
	require.True(t, errors.As(err, &httpErr))
	assert.Equal(t, http.StatusNotFound, httpErr.StatusCode)
	require.Len(t, httpErr.Errors, 1)
	assert.Equal(t, "recommendation not found", httpErr.Errors[0].Title)
}

func TestClient_Recommendations_V1_Get_RejectsInvalidIDs(t *testing.T) {
	client, srv := prepareTestClient(t, endpointConfig{
		Path: "api/recommendations/v1",
		TestRequestFunc: func(t *testing.T, r *http.Request) {
			t.Errorf("unexpected request to %s", r.URL)
		},
	})
	defer srv.Close()

	for _, id := range []string{"", ".", ".."} {
		_, err := client.Recommendations().V1().Get(context.Background(), id)
		require.Error(t, err, "id %q", id)
		assert.Contains(t, err.Error(), "invalid recommendation ID")
	}
}

func testRecommendation() recommendationsV1.Recommendation {
	return recommendationsV1.Recommendation{
		ID:          "6f0b5c3e-4d1a-4a7e-9a59-2f1f0f3b7c11",
		IssueFamily: recommendationsV1.IssueFamilyNoData,
		Subject: recommendationsV1.Subject{
			Kind:    recommendationsV1.SubjectKindDirect,
			Project: "payments",
			Name:    "prometheus",
		},
		CompletedAt: time.Date(2026, 11, 30, 10, 5, 0, 0, time.UTC),
		Actions: []recommendationsV1.Action{{
			Kind:        "check_source_credentials",
			Reason:      "Collection logs show 401 responses since 09:12.",
			Description: "Check whether the API key was rotated or revoked.",
			SLOs:        []recommendationsV1.SLOReference{{Project: "payments", Name: "latency"}},
		}},
	}
}
