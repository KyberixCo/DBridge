package coderepo

import (
	"context"
	"errors"
	"sync"
)

// ErrRepositoryChanged reports a query whose repository is no longer selected.
var ErrRepositoryChanged = errors.New("the selected repository changed")

// Session holds the one repository the user approved. Each selection has its
// own identifier, so a late answer about a previous one is never delivered.
// The zero value is ready to use.
type Session struct {
	mu      sync.Mutex
	current *Repository
	id      uint64
	ctx     context.Context // Cancelled when running queries must stop.
	cancel  context.CancelFunc
}

// Select replaces the repository. A selection that fails keeps the previous one.
func (s *Session) Select(ctx context.Context, path string) (uint64, error) {
	next, err := Open(ctx, path)
	if err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.replace(next)
	return s.id, nil
}

// replace must be called with mu held.
func (s *Session) replace(next *Repository) {
	s.stop()
	if s.current != nil {
		_ = s.current.Close()
	}
	s.current = next
	s.id++
}

func (s *Session) stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.ctx, s.cancel = context.WithCancel(context.Background())
}

// Current reports the selection, if any.
func (s *Session) Current() (id uint64, path string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == nil {
		return 0, "", false
	}
	return s.id, s.current.path, true
}

// Do runs a query against the selection identified by id. Its result must be
// discarded when Do returns an error.
func (s *Session) Do(parent context.Context, id uint64, query func(context.Context, *Repository) error) error {
	s.mu.Lock()
	repository, selection := s.current, s.ctx
	if repository == nil || id != s.id {
		s.mu.Unlock()
		return ErrRepositoryChanged
	}
	s.mu.Unlock()

	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	defer context.AfterFunc(selection, cancel)()
	err := query(ctx, repository)

	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case id != s.id:
		return ErrRepositoryChanged
	case selection.Err() != nil:
		return context.Canceled
	}
	return err
}

// Cancel stops running queries and keeps the selection.
func (s *Session) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stop()
}

// Close cancels running queries and releases the repository.
func (s *Session) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.replace(nil)
}
