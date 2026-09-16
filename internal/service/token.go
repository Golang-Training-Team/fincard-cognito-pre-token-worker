package service

import "strings"

// TokenService transforms Cognito group membership into token claim values.
type TokenService struct{}

func NewTokenService() *TokenService {
	return &TokenService{}
}

// GroupsClaim returns the comma-separated groups claim and whether it should be emitted.
func (s *TokenService) GroupsClaim(groups []string) (string, bool) {
	if len(groups) == 0 {
		return "", false
	}

	return strings.Join(groups, ","), true
}
