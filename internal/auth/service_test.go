package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"instant/internal/session"
)

type mockStore struct {
	session.Store
	values map[string]string
	counts map[string]int64
}

func (m *mockStore) Get(ctx context.Context, key string) (string, error) {
	if v, ok := m.values[key]; ok {
		return v, nil
	}
	return "", errors.New("not found")
}

func (m *mockStore) Delete(ctx context.Context, key string) error {
	delete(m.values, key)
	delete(m.counts, key)
	return nil
}

func (m *mockStore) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	m.counts[key]++
	return m.counts[key], nil
}

func TestVerifyCodeOnly_AttemptLimit(t *testing.T) {
	ctx := context.Background()
	email := "user@example.com"
	store := &mockStore{values: map[string]string{"code:" + email: "123456"}, counts: map[string]int64{}}
	s := &service{codeStore: store}

	for i := 1; i < MaxCodeAttempts; i++ {
		if err := s.VerifyCodeOnly(ctx, email, "000000"); err != ErrInvalidCode {
			t.Fatalf("attempt %d: expected ErrInvalidCode, got %v", i, err)
		}
	}
	if err := s.VerifyCodeOnly(ctx, email, "123456"); err != nil {
		t.Fatalf("last allowed attempt: expected success, got %v", err)
	}

	// Success resets the counter
	store.values["code:"+email] = "234567"
	for i := 1; i <= MaxCodeAttempts; i++ {
		if err := s.VerifyCodeOnly(ctx, email, "000000"); err != ErrInvalidCode {
			t.Fatalf("attempt %d: expected ErrInvalidCode, got %v", i, err)
		}
	}
	if _, err := s.VerifyCode(ctx, email, "234567", "user1"); err != ErrTooManyAttempts {
		t.Errorf("correct code over the limit: expected ErrTooManyAttempts, got %v", err)
	}

	// A new code does not
	store.values["code:"+email] = "345678"
	if err := s.VerifyCodeOnly(ctx, email, "345678"); err != ErrTooManyAttempts {
		t.Errorf("new code over the limit: expected ErrTooManyAttempts, got %v", err)
	}
}
