package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestMemoryStoreCRUDAndPrefix(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	var s Store = NewMemoryStore()

	// Missing key returns ErrNotFound.
	if _, err := s.Read(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Read(missing) error = %v, want ErrNotFound", err)
	}

	// Write and Read.
	if err := s.Write(ctx, "aoc/spec/2015-1-1", []byte("prose-1")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if err := s.Write(ctx, "aoc/spec/2015-1-2", []byte("prose-2")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if err := s.Write(ctx, "aoc/input/2015-1", []byte("input-1")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	got, err := s.Read(ctx, "aoc/spec/2015-1-1")
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if !bytes.Equal(got, []byte("prose-1")) {
		t.Fatalf("Read got %q, want %q", got, "prose-1")
	}

	// Overwrite existing key.
	if err := s.Write(ctx, "aoc/spec/2015-1-1", []byte("prose-1-v2")); err != nil {
		t.Fatalf("Overwrite failed: %v", err)
	}
	got, err = s.Read(ctx, "aoc/spec/2015-1-1")
	if err != nil {
		t.Fatalf("Read after overwrite failed: %v", err)
	}
	if !bytes.Equal(got, []byte("prose-1-v2")) {
		t.Fatalf("Read after overwrite got %q, want %q", got, "prose-1-v2")
	}

	// GetKeys with prefix returns sorted keys.
	keys, err := s.GetKeys(ctx, "aoc/spec/")
	if err != nil {
		t.Fatalf("GetKeys failed: %v", err)
	}
	wantKeys := []string{"aoc/spec/2015-1-1", "aoc/spec/2015-1-2"}
	if !reflect.DeepEqual(keys, wantKeys) {
		t.Fatalf("GetKeys(aoc/spec/) = %v, want %v", keys, wantKeys)
	}

	allKeys, err := s.GetKeys(ctx, "")
	if err != nil {
		t.Fatalf("GetKeys(\"\") failed: %v", err)
	}
	wantAll := []string{"aoc/input/2015-1", "aoc/spec/2015-1-1", "aoc/spec/2015-1-2"}
	if !reflect.DeepEqual(allKeys, wantAll) {
		t.Fatalf("GetKeys(\"\") = %v, want %v", allKeys, wantAll)
	}

	// Delete and verify idempotency.
	if err := s.Delete(ctx, "aoc/spec/2015-1-1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if err := s.Delete(ctx, "aoc/spec/2015-1-1"); err != nil {
		t.Fatalf("Second Delete failed: %v", err)
	}
	if _, err := s.Read(ctx, "aoc/spec/2015-1-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Read after Delete error = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreDefensiveCopy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewMemoryStore()

	orig := []byte("secret-value")
	if err := s.Write(ctx, "k", orig); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	// Mutating caller slice after Write must not affect stored bytes.
	orig[0] = 'X'

	read1, err := s.Read(ctx, "k")
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if !bytes.Equal(read1, []byte("secret-value")) {
		t.Fatalf("Read after caller mutation = %q, want %q", read1, "secret-value")
	}

	// Mutating returned slice must not affect subsequent Reads.
	read1[0] = 'Y'
	read2, err := s.Read(ctx, "k")
	if err != nil {
		t.Fatalf("Second Read failed: %v", err)
	}
	if !bytes.Equal(read2, []byte("secret-value")) {
		t.Fatalf("Read after read1 mutation = %q, want %q", read2, "secret-value")
	}
}

func TestMemoryStoreContextCanceled(t *testing.T) {
	t.Parallel()
	s := NewMemoryStore()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := s.Write(ctx, "k", []byte("v")); !errors.Is(err, context.Canceled) {
		t.Fatalf("Write canceled err = %v, want context.Canceled", err)
	}
	if _, err := s.Read(ctx, "k"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Read canceled err = %v, want context.Canceled", err)
	}
	if err := s.Delete(ctx, "k"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Delete canceled err = %v, want context.Canceled", err)
	}
	if _, err := s.GetKeys(ctx, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetKeys canceled err = %v, want context.Canceled", err)
	}
}

func TestMemoryStoreConcurrency(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewMemoryStore()

	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				key := fmt.Sprintf("worker/%d/%d", id%4, i%5)
				val := []byte(fmt.Sprintf("val-%d-%d", id, i))
				if err := s.Write(ctx, key, val); err != nil {
					t.Errorf("Write error: %v", err)
				}
				_, _ = s.Read(ctx, key)
				_, _ = s.GetKeys(ctx, "worker/")
				if i%7 == 0 {
					_ = s.Delete(ctx, key)
				}
			}
		}(g)
	}
	wg.Wait()
}
