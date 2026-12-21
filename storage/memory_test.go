// Copyright © 2024 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package storage

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/supaapps/fosite"
)

func TestMemoryStore_Authenticate(t *testing.T) {
	type fields struct {
		Users      map[string]MemoryUserRelation
		usersMutex sync.RWMutex
	}
	type args struct {
		in0    context.Context
		name   string
		secret string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr error
	}{
		{
			name: "invalid_password",
			args: args{
				name:   "peter",
				secret: "invalid",
			},
			fields: fields{
				Users: map[string]MemoryUserRelation{
					"peter": {
						Username: "peter",
						Password: "secret",
					},
				},
			},
			// ResourceOwnerPasswordCredentialsGrantHandler expects ErrNotFound
			wantErr: fosite.ErrNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &MemoryStore{
				Users:      tt.fields.Users,
				usersMutex: tt.fields.usersMutex,
			}
			if _, err := s.Authenticate(tt.args.in0, tt.args.name, tt.args.secret); err == nil || !errors.Is(err, tt.wantErr) {
				t.Errorf("Authenticate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConcurrentRefreshTokenRevocation(t *testing.T) {
	ctx := context.Background()
	s := NewMemoryStore()
	req := fosite.NewRequest()
	id := req.GetID()
	if err := s.CreateRefreshTokenSession(ctx, "refresh", "access", req); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			_, err := s.GetRefreshTokenSession(ctx, "refresh", nil)
			if err != nil && !errors.Is(err, fosite.ErrInactiveToken) {
				t.Error(err)
				return
			}
		}
	}()
	for i := 0; i < 100; i++ {
		if err := s.RevokeRefreshToken(ctx, id); err != nil {
			t.Error(err)
			break
		}
	}
	wg.Wait()
	if _, err := s.GetRefreshTokenSession(ctx, "refresh", nil); !errors.Is(err, fosite.ErrInactiveToken) {
		t.Fatalf("expected inactive token, got %v", err)
	}
}
