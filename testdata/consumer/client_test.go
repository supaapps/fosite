package consumer_test

import (
	"context"
	"testing"

	"github.com/go-jose/go-jose/v4"
	"github.com/supaapps/fosite"
	"github.com/supaapps/fosite/handler/rfc7523"
	"github.com/supaapps/fosite/storage"
)

type client struct {
	*fosite.DefaultOpenIDConnectClient
	keys jose.JSONWebKeySet
}

func (c *client) GetJSONWebKeys() *jose.JSONWebKeySet { return &c.keys }

type store struct {
	*storage.MemoryStore
	keys jose.JSONWebKeySet
}

func (s *store) GetPublicKeys(context.Context, string, string) (*jose.JSONWebKeySet, error) {
	return &s.keys, nil
}

func TestConsumer(t *testing.T) {
	var c interface {
		fosite.OpenIDConnectClient
		fosite.Client
	} = &client{DefaultOpenIDConnectClient: &fosite.DefaultOpenIDConnectClient{DefaultClient: &fosite.DefaultClient{ID: "example"}}}
	var s rfc7523.RFC7523KeyStorage = &store{MemoryStore: storage.NewMemoryStore(), keys: *c.GetJSONWebKeys()}
	keys, err := s.GetPublicKeys(context.Background(), "issuer", c.GetID())
	if err != nil || keys == nil || c.GetID() != "example" {
		t.Fatalf("unexpected client or key set: %v", err)
	}
}
