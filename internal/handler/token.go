package handler

import (
	"context"

	"github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/service"
	"github.com/aws/aws-lambda-go/events"
)

const groupsClaim = "groups"

type TokenHandler struct {
	service *service.TokenService
}

func NewTokenHandler(tokenService *service.TokenService) *TokenHandler {
	return &TokenHandler{service: tokenService}
}

// Handle copies Cognito group membership into a simple claim in both user tokens.
func (h *TokenHandler) Handle(
	_ context.Context,
	event events.CognitoEventUserPoolsPreTokenGenV2_0,
) (events.CognitoEventUserPoolsPreTokenGenV2_0, error) {
	details := &event.Response.ClaimsAndScopeOverrideDetails
	details.IDTokenGeneration.ClaimsToAddOrOverride = cloneClaims(
		details.IDTokenGeneration.ClaimsToAddOrOverride,
	)
	details.AccessTokenGeneration.ClaimsToAddOrOverride = cloneClaims(
		details.AccessTokenGeneration.ClaimsToAddOrOverride,
	)

	// Cognito treats an empty groupOverrideDetails response as a request to suppress
	// native group claims, so always return the group configuration it supplied.
	details.GroupOverrideDetails = event.Request.GroupConfiguration

	claim, emit := h.service.GroupsClaim(event.Request.GroupConfiguration.GroupsToOverride)
	if emit {
		details.IDTokenGeneration.ClaimsToAddOrOverride[groupsClaim] = claim
		details.AccessTokenGeneration.ClaimsToAddOrOverride[groupsClaim] = claim
	} else {
		delete(details.IDTokenGeneration.ClaimsToAddOrOverride, groupsClaim)
		delete(details.AccessTokenGeneration.ClaimsToAddOrOverride, groupsClaim)
	}

	return event, nil
}

func cloneClaims(source map[string]interface{}) map[string]interface{} {
	claims := make(map[string]interface{}, len(source)+1)
	for key, value := range source {
		claims[key] = value
	}
	return claims
}
