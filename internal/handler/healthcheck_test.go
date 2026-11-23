package handler

import "testing"

func TestHealthCheck(t *testing.T) {
	t.Parallel()
	testCase := []struct {
		name string
	}{
		{
			name: "success",
		},
	}
	for _, tc := range testCase {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
		})
	}
}
