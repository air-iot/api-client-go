package filter

import (
	"context"

	"github.com/go-kratos/kratos/v2/selector"
)

// MatchesMetadata requires every configured label and allows extra node labels.
func MatchesMetadata(wanted, actual map[string]string) bool {
	for key, value := range wanted {
		if got, ok := actual[key]; !ok || got != value {
			return false
		}
	}
	return true
}

// Metadata selects nodes matching the configured labels.
func Metadata(metadata map[string]string) selector.NodeFilter {
	return func(_ context.Context, nodes []selector.Node) []selector.Node {
		if len(metadata) == 0 {
			return nodes
		}
		newNodes := nodes[:0]
		for _, n := range nodes {
			if MatchesMetadata(metadata, n.Metadata()) {
				newNodes = append(newNodes, n)
			}
		}
		return newNodes
	}
}
