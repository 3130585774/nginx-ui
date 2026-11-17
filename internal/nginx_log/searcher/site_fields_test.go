package searcher

import (
	"context"
	"github.com/0xJacky/Nginx-UI/internal/nginx_log/indexer"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSiteFieldsSurviveStorageAndProjection(t *testing.T) {
	docs := parityDocs(1)
	docs[0].Fields.Raw = `{"host":"request.example","server_name":"configured.example"}`
	s := newColumnarForDocs(t, docs)
	for _, fields := range [][]string{nil, {"*"}, {"host", "server_name"}} {
		res, err := s.Search(context.Background(), &SearchRequest{Fields: fields, Limit: 10})
		require.NoError(t, err)
		require.Len(t, res.Hits, 1)
		require.Equal(t, "request.example", res.Hits[0].Fields["host"])
		require.Equal(t, "configured.example", res.Hits[0].Fields["server_name"])
		if len(fields) == 2 {
			require.Len(t, res.Hits[0].Fields, 2)
		}
	}
	// Existing combined segments remain readable without a migration.
	s = newColumnarForDocs(t, []*indexer.Document{parityDocs(1)[0]})
	res, err := s.Search(context.Background(), &SearchRequest{Limit: 10})
	require.NoError(t, err)
	require.Equal(t, "", res.Hits[0].Fields["server_name"])
}
