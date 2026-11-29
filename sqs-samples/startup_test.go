package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type stubMongoPinger struct {
	ping func(context.Context, *readpref.ReadPref) error
}

func (s stubMongoPinger) Ping(ctx context.Context, rp *readpref.ReadPref) error {
	return s.ping(ctx, rp)
}

// Startup MongoDB ping completes two sequential handshakes on a fresh client
// (SDAM discovery + pool checkout and ping), so its budget must cover at least
// two consumer call budgets (2 * mongoCallTimeout = 60 s) instead of the old
// 10 s ceiling that timed out under CPU starvation.
// Mutation: revert mongoStartupTimeout to 10s.
func TestStartupMongoPingBudget(t *testing.T) {
	wantMin := 2 * mongoCallTimeout

	t.Run("sets at least 2x mongoCallTimeout deadline with nil readpref", func(t *testing.T) {
		var sawDeadline time.Time
		var hasDeadline bool
		var sawRP *readpref.ReadPref
		before := time.Now()
		err := pingMongo(context.Background(), stubMongoPinger{
			ping: func(ctx context.Context, rp *readpref.ReadPref) error {
				sawDeadline, hasDeadline = ctx.Deadline()
				sawRP = rp
				return nil
			},
		})
		if err != nil {
			t.Fatalf("pingMongo returned unexpected error: %v", err)
		}
		if !hasDeadline {
			t.Fatal("pingMongo passed a context with no deadline")
		}
		if sawRP != nil {
			t.Fatalf("pingMongo passed readpref %v, want nil", sawRP)
		}
		budget := sawDeadline.Sub(before)
		if budget < wantMin-time.Second {
			t.Fatalf("startup ping budget = %v, want at least %v (2x mongoCallTimeout)", budget, wantMin)
		}
	})

	t.Run("propagates ping error", func(t *testing.T) {
		wantErr := errors.New("connection refused")
		err := pingMongo(context.Background(), stubMongoPinger{
			ping: func(context.Context, *readpref.ReadPref) error { return wantErr },
		})
		if !errors.Is(err, wantErr) {
			t.Fatalf("pingMongo error = %v, want %v", err, wantErr)
		}
	})

	t.Run("honors parent cancellation", func(t *testing.T) {
		parent, cancel := context.WithCancel(context.Background())
		cancel()
		err := pingMongo(parent, stubMongoPinger{
			ping: func(ctx context.Context, _ *readpref.ReadPref) error { return ctx.Err() },
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("pingMongo with canceled parent = %v, want context.Canceled", err)
		}
	})
}

// New's mongo.Connect deadline must match the startup budget rather than the
// old 10 s timeout, while preserving the exact URI (no maxTimeMS or wire
// changes).
// Mutation: hardcode 10*time.Second in newMongoClient.
func TestNewMongoClientConnectBudget(t *testing.T) {
	wantMin := 2 * mongoCallTimeout
	var sawDeadline time.Time
	var hasDeadline bool
	var sawURI string
	before := time.Now()
	_, err := newMongoClient("localhost:27017", "keploy", func(ctx context.Context, opts ...*options.ClientOptions) (*mongo.Client, error) {
		sawDeadline, hasDeadline = ctx.Deadline()
		if len(opts) > 0 {
			sawURI = opts[0].GetURI()
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("newMongoClient returned unexpected error: %v", err)
	}
	if !hasDeadline {
		t.Fatal("newMongoClient passed a context with no deadline")
	}
	budget := sawDeadline.Sub(before)
	if budget < wantMin-time.Second {
		t.Fatalf("mongo.Connect startup budget = %v, want at least %v", budget, wantMin)
	}
	wantURI := "mongodb://localhost:27017/keploy?retryWrites=true&w=majority"
	if sawURI != wantURI {
		t.Fatalf("URI = %q, want %q", sawURI, wantURI)
	}
}
