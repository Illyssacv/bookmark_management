package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGeneratePassword(t *testing.T) {
	t.Parallel()
	testCase := []struct {
		name           string
		expectedLength int
		expectedError  error
	}{
		{
			name:           "success",
			expectedLength: 12,
			expectedError:  nil,
		},
		{
			name:           "success with custom length",
			expectedLength: 2000,
			expectedError:  nil,
		},
		{
			name:           "success with custom length",
			expectedLength: 1,
			expectedError:  nil,
		},
	}
	for _, tc := range testCase {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := NewGenPass()
			pass, err := svc.GeneratePassword(tc.expectedLength)
			assert.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expectedLength, len(pass))
		})
	}
}
