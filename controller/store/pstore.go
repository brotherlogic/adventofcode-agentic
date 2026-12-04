package store

import (
	"context"
	"fmt"
	"sort"
	"sync"

	pstoreclient "github.com/brotherlogic/pstore/client"
	pstorepb "github.com/brotherlogic/pstore/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
)

// DefaultPStoreAddr is the in-cluster gRPC address used by brotherlogic/pstore.
const DefaultPStoreAddr = "pstore.pstore:8080"

// PStore adapts brotherlogic/pstore's PStoreClient to the Store interface.
// When created with NewLazyPStore, no network dial occurs until the first RPC.
type PStore struct {
	mu     sync.Mutex
	client pstoreclient.PStoreClient
	dialFn func() (pstoreclient.PStoreClient, error)
}

// NewPStore wraps an already-constructed PStoreClient without dialing.
func NewPStore(client pstoreclient.PStoreClient) *PStore {
	return &PStore{client: client}
}

// NewLazyPStore returns a PStore adapter that dials only on the first Store call.
// If dialFn is nil, pstoreclient.GetClient is used.
func NewLazyPStore(dialFn func() (pstoreclient.PStoreClient, error)) *PStore {
	if dialFn == nil {
		dialFn = pstoreclient.GetClient
	}
	return &PStore{dialFn: dialFn}
}

// DialPStore explicitly dials pstore (pstore.pstore:8080) and returns a PStore adapter.
func DialPStore() (*PStore, error) {
	client, err := pstoreclient.GetClient()
	if err != nil {
		return nil, fmt.Errorf("dial pstore (%s): %w", DefaultPStoreAddr, err)
	}
	return NewPStore(client), nil
}

func (p *PStore) getClient() (pstoreclient.PStoreClient, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.client != nil {
		return p.client, nil
	}
	if p.dialFn == nil {
		return nil, fmt.Errorf("pstore client is not configured")
	}
	c, err := p.dialFn()
	if err != nil {
		return nil, err
	}
	p.client = c
	return p.client, nil
}

// Read fetches key from pstore, wrapping codes.NotFound with ErrNotFound.
func (p *PStore) Read(ctx context.Context, key string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := p.getClient()
	if err != nil {
		return nil, err
	}
	resp, err := c.Read(ctx, &pstorepb.ReadRequest{Key: key})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, fmt.Errorf("%w: %v", ErrNotFound, err)
		}
		return nil, err
	}
	return append([]byte(nil), resp.GetValue().GetValue()...), nil
}

// Write stores val under key in pstore wrapped in google.protobuf.Any.
func (p *PStore) Write(ctx context.Context, key string, val []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c, err := p.getClient()
	if err != nil {
		return err
	}
	copied := append([]byte(nil), val...)
	_, err = c.Write(ctx, &pstorepb.WriteRequest{
		Key:   key,
		Value: &anypb.Any{Value: copied},
	})
	return err
}

// Delete removes key from pstore.
func (p *PStore) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c, err := p.getClient()
	if err != nil {
		return err
	}
	_, err = c.Delete(ctx, &pstorepb.DeleteRequest{Key: key})
	return err
}

// GetKeys lists all keys matching prefix in sorted order.
func (p *PStore) GetKeys(ctx context.Context, prefix string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := p.getClient()
	if err != nil {
		return nil, err
	}
	resp, err := c.GetKeys(ctx, &pstorepb.GetKeysRequest{Prefix: prefix})
	if err != nil {
		return nil, err
	}
	keys := append([]string(nil), resp.GetKeys()...)
	sort.Strings(keys)
	return keys, nil
}
