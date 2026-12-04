package store

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"

	pstoreclient "github.com/brotherlogic/pstore/client"
)

func TestPStoreLazyDialAndRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var dialCount atomic.Int32
	tc := pstoreclient.GetTestClient()

	s := NewLazyPStore(func() (pstoreclient.PStoreClient, error) {
		dialCount.Add(1)
		return tc, nil
	})

	// Construction must never dial pstore.
	if got := dialCount.Load(); got != 0 {
		t.Fatalf("dialCount after NewLazyPStore = %d, want 0", got)
	}

	if _, err := s.Read(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Read(missing) = %v, want ErrNotFound", err)
	}
	if got := dialCount.Load(); got != 1 {
		t.Fatalf("dialCount after first RPC = %d, want 1", got)
	}

	if err := s.Write(ctx, "aoc/k1", []byte("v1")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if err := s.Write(ctx, "aoc/k2", []byte("v2")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if err := s.Write(ctx, "other/k3", []byte("v3")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	// Subsequent calls reuse the dialed client.
	if got := dialCount.Load(); got != 1 {
		t.Fatalf("dialCount after subsequent RPCs = %d, want 1", got)
	}

	got, err := s.Read(ctx, "aoc/k1")
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if !bytes.Equal(got, []byte("v1")) {
		t.Fatalf("Read got %q, want %q", got, "v1")
	}

	keys, err := s.GetKeys(ctx, "aoc/")
	if err != nil {
		t.Fatalf("GetKeys failed: %v", err)
	}
	wantKeys := []string{"aoc/k1", "aoc/k2"}
	if !reflect.DeepEqual(keys, wantKeys) {
		t.Fatalf("GetKeys = %v, want %v", keys, wantKeys)
	}

	if err := s.Delete(ctx, "aoc/k1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := s.Read(ctx, "aoc/k1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Read after Delete = %v, want ErrNotFound", err)
	}
}

func TestPStoreLazyDialErrorRetries(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var attempts atomic.Int32
	tc := pstoreclient.GetTestClient()
	dialErr := errors.New("dial failed")

	s := NewLazyPStore(func() (pstoreclient.PStoreClient, error) {
		if attempts.Add(1) == 1 {
			return nil, dialErr
		}
		return tc, nil
	})

	if err := s.Write(ctx, "k", []byte("v")); !errors.Is(err, dialErr) {
		t.Fatalf("first Write error = %v, want %v", err, dialErr)
	}
	if err := s.Write(ctx, "k", []byte("v")); err != nil {
		t.Fatalf("second Write after retry failed: %v", err)
	}
	if got := attempts.Load(); got != 2 {
		t.Fatalf("dial attempts = %d, want 2", got)
	}
}
