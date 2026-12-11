package config

import (
	"slices"

	"github.com/Saransh-Jainbu/nestnas/internal/auth"
)

type FolderShare struct {
	ID        string `json:"id"`
	Owner     string `json:"owner"`
	Recipient string `json:"recipient"`
	Path      string `json:"path"`
	Write     bool   `json:"write"`
}

func (s *Store) FolderShares(user string) []FolderShare {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []FolderShare{}
	for _, share := range s.c.FolderShares {
		if share.Owner == user || share.Recipient == user {
			out = append(out, share)
		}
	}
	return out
}

func (s *Store) AddFolderShare(owner, recipient, path string, write bool) (FolderShare, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	exists := func(name string) bool {
		return slices.ContainsFunc(s.c.Users, func(u User) bool { return u.Name == name })
	}
	if owner == recipient || !exists(owner) || !exists(recipient) {
		return FolderShare{}, ErrInvalid
	}
	for _, share := range s.c.FolderShares {
		if share.Owner == owner && share.Recipient == recipient && share.Path == path {
			return FolderShare{}, ErrExists
		}
	}
	share := FolderShare{ID: auth.Token(16), Owner: owner, Recipient: recipient, Path: path, Write: write}
	before := s.c.FolderShares
	s.c.FolderShares = append(before, share)
	if err := s.save(); err != nil {
		s.c.FolderShares = before
		return FolderShare{}, err
	}
	return share, nil
}

func (s *Store) DeleteFolderShare(user, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.removeFolderShares(func(share FolderShare) bool {
		return share.ID == id && (share.Owner == user || share.Recipient == user)
	})
}

// Call with the store locked.
func (s *Store) removeFolderShares(match func(FolderShare) bool) error {
	before := s.c.FolderShares
	after := slices.DeleteFunc(slices.Clone(before), match)
	if len(after) == len(before) {
		return ErrNotFound
	}
	s.c.FolderShares = after
	if err := s.save(); err != nil {
		s.c.FolderShares = before
		return err
	}
	return nil
}
