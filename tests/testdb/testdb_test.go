package testdb

import "testing"

func TestCheckTestDatabase(t *testing.T) {
	testCases := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"test database", "postgres://user:pass@localhost:5432/ghafwa_test?sslmode=disable", false},
		{"development database", "postgres://user:pass@localhost:5432/ghafwa?sslmode=disable", true},
		{"name that only contains test", "postgres://user:pass@localhost:5432/test_ghafwa", true},
		{"not a url", "://broken", true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := checkTestDatabase(testCase.url)
			if (err != nil) != testCase.wantErr {
				t.Errorf("got error %v, want error: %v", err, testCase.wantErr)
			}
		})
	}
}
