package filter

import "testing"

func TestMatchesMetadata(t *testing.T) {
	node := map[string]string{"env": "dev", "region": "cn"}
	for _, tc := range []struct {
		wanted map[string]string
		match  bool
	}{
		{nil, true},
		{map[string]string{"env": "dev"}, true},
		{map[string]string{"env": "prod"}, false},
		{map[string]string{"env": "dev", "zone": "a"}, false},
		{map[string]string{"zone": ""}, false},
	} {
		if got := MatchesMetadata(tc.wanted, node); got != tc.match {
			t.Errorf("labels %v: got %v, want %v", tc.wanted, got, tc.match)
		}
	}
}
