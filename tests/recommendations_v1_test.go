//go:build e2e_test

package tests

import (
	"errors"
	"net/http"
	"testing"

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

func Test_Recommendations_V1_Get_NotFound(t *testing.T) {
	t.Parallel()

	_, err := client.Recommendations().V1().Get(t.Context(), "00000000-0000-4000-8000-000000000000")
	var httpErr *sdk.HTTPError
	require.True(t, errors.As(err, &httpErr), "expected %T, got: %v", httpErr, err)
	assert.Equal(t, http.StatusNotFound, httpErr.StatusCode)
}
