package user

import (
	"context"
	"time"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/pagination"
)

// Repository is what the service needs from storage. It is declared here,
// where it is used, not next to the implementation.
type Repository interface {
	// Create stores u and sets u.ID.
	Create(ctx context.Context, u *User) error
	// Get returns ErrNotFound or ErrInvalidID.
	Get(ctx context.Context, id string) (*User, error)
	// List returns up to limit users ordered by id, after afterID ("" = first page).
	List(ctx context.Context, afterID string, limit int) ([]User, error)
	// Update stores name, email and UpdatedAt and fills u with the stored user.
	Update(ctx context.Context, u *User) error
	// Delete returns ErrNotFound when nothing was deleted.
	Delete(ctx context.Context, id string) error
}

// Service holds the user business rules.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService creates the service. now is injectable for tests (use time.Now).
func NewService(repo Repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

// Create stores a new user.
func (s *Service) Create(ctx context.Context, name, email string) (*User, error) {
	now := s.now().UTC()
	u := &User{Name: name, Email: email, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// Get returns one user.
func (s *Service) Get(ctx context.Context, id string) (*User, error) {
	return s.repo.Get(ctx, id)
}

// List returns one page of users. req must already be normalized.
func (s *Service) List(ctx context.Context, req pagination.Request) (pagination.Page[User], error) {
	after, err := req.AfterID()
	if err != nil {
		return pagination.Page[User]{}, err
	}
	users, err := s.repo.List(ctx, after, req.Limit+1)
	if err != nil {
		return pagination.Page[User]{}, err
	}
	return req.Build(users, func(u User) string { return u.ID }), nil
}

// Update changes name and email.
func (s *Service) Update(ctx context.Context, id, name, email string) (*User, error) {
	u := &User{ID: id, Name: name, Email: email, UpdatedAt: s.now().UTC()}
	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// Delete removes a user.
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
