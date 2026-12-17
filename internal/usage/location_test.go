package usage

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocation(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		want   error
	}{
		{200, `{"paidTier":{"name":"Pro"},"ineligibleTiers":[{"reasonCode":"UNSUPPORTED_LOCATION"}]}`, ErrLocation},
		{200, `{"ineligibleTiers":[{"reasonCode":"OTHER"}]}`, nil},
		{403, `{"error":{"message":"Your location is not eligible for this service at this time."}}`, ErrLocation},
		{403, `{"error":{"details":[{"reason":"UNSUPPORTED_LOCATION"}]}}`, ErrLocation},
		{403, `{"error":{"details":[{"reason":"IAM_PERMISSION_DENIED"}]}}`, ErrForbidden},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			fmt.Fprint(w, tc.body)
		}))
		c := Client{Endpoint: server.URL + "/v1internal"}
		_, _, err := c.loadCodeAssist(context.Background(), "fake", nil)
		server.Close()
		if err != tc.want {
			t.Errorf("%s: got %v, want %v", tc.body, err, tc.want)
		}
	}
}
