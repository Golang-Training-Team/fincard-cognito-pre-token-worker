package handler

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/service"
	"github.com/aws/aws-lambda-go/events"
)

func TestTokenHandlerAddsGroupsToBothTokens(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		groups []string
		want   string
	}{
		{name: "single group", groups: []string{"customer"}, want: "customer"},
		{name: "multiple groups", groups: []string{"customer", "admin"}, want: "customer,admin"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			event := fullEvent(tt.groups)
			got, err := newHandler().Handle(context.Background(), event)
			if err != nil {
				t.Fatalf("Handle() error = %v", err)
			}

			idClaim := got.Response.ClaimsAndScopeOverrideDetails.IDTokenGeneration.ClaimsToAddOrOverride[groupsClaim]
			accessClaim := got.Response.ClaimsAndScopeOverrideDetails.AccessTokenGeneration.ClaimsToAddOrOverride[groupsClaim]
			if idClaim != tt.want || accessClaim != tt.want {
				t.Fatalf("groups claims = (%v, %v), want (%q, %q)", idClaim, accessClaim, tt.want, tt.want)
			}
		})
	}
}

func TestTokenHandlerAddsEmailToAccessToken(t *testing.T) {
	t.Parallel()

	event := fullEvent([]string{"customer"})
	got, err := newHandler().Handle(context.Background(), event)
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	accessClaims := got.Response.ClaimsAndScopeOverrideDetails.AccessTokenGeneration.ClaimsToAddOrOverride
	if accessClaims[emailClaim] != "user@example.com" {
		t.Fatalf("access token email claim = %v, want %q", accessClaims[emailClaim], "user@example.com")
	}
	if _, exists := got.Response.ClaimsAndScopeOverrideDetails.IDTokenGeneration.ClaimsToAddOrOverride[emailClaim]; exists {
		t.Error("ID token email should not be overridden")
	}
}

func TestTokenHandlerOmitsMissingEmail(t *testing.T) {
	t.Parallel()

	for _, email := range []string{"", "missing"} {
		t.Run(email, func(t *testing.T) {
			t.Parallel()

			event := fullEvent([]string{"customer"})
			if email == "missing" {
				delete(event.Request.UserAttributes, emailClaim)
			} else {
				event.Request.UserAttributes[emailClaim] = email
			}

			got, err := newHandler().Handle(context.Background(), event)
			if err != nil {
				t.Fatalf("Handle() error = %v", err)
			}
			if _, exists := got.Response.ClaimsAndScopeOverrideDetails.AccessTokenGeneration.ClaimsToAddOrOverride[emailClaim]; exists {
				t.Error("access token email claim should be omitted")
			}
		})
	}
}

func TestTokenHandlerOmitsGroupsForNoMembership(t *testing.T) {
	t.Parallel()

	for _, groups := range [][]string{nil, {}} {
		event := fullEvent(groups)
		event.Response.ClaimsAndScopeOverrideDetails.IDTokenGeneration.ClaimsToAddOrOverride[groupsClaim] = "stale"
		event.Response.ClaimsAndScopeOverrideDetails.AccessTokenGeneration.ClaimsToAddOrOverride[groupsClaim] = "stale"

		got, err := newHandler().Handle(context.Background(), event)
		if err != nil {
			t.Fatalf("Handle() error = %v", err)
		}
		if _, exists := got.Response.ClaimsAndScopeOverrideDetails.IDTokenGeneration.ClaimsToAddOrOverride[groupsClaim]; exists {
			t.Error("ID token groups claim should be omitted")
		}
		if _, exists := got.Response.ClaimsAndScopeOverrideDetails.AccessTokenGeneration.ClaimsToAddOrOverride[groupsClaim]; exists {
			t.Error("access token groups claim should be omitted")
		}
	}
}

func TestTokenHandlerPreservesEventAndNativeGroupConfiguration(t *testing.T) {
	t.Parallel()

	event := fullEvent([]string{"customer", "admin"})
	originalRequest := event.Request
	originalHeader := event.CognitoEventUserPoolsHeader
	originalIDSuppress := append([]string(nil), event.Response.ClaimsAndScopeOverrideDetails.IDTokenGeneration.ClaimsToSuppress...)
	originalAccessSuppress := append([]string(nil), event.Response.ClaimsAndScopeOverrideDetails.AccessTokenGeneration.ClaimsToSuppress...)
	originalScopesToAdd := append([]string(nil), event.Response.ClaimsAndScopeOverrideDetails.AccessTokenGeneration.ScopesToAdd...)

	got, err := newHandler().Handle(context.Background(), event)
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if !reflect.DeepEqual(got.CognitoEventUserPoolsHeader, originalHeader) {
		t.Error("event header was changed")
	}
	if !reflect.DeepEqual(got.Request, originalRequest) {
		t.Error("event request was changed")
	}
	details := got.Response.ClaimsAndScopeOverrideDetails
	if !reflect.DeepEqual(details.GroupOverrideDetails, originalRequest.GroupConfiguration) {
		t.Fatalf("group override = %#v, want %#v", details.GroupOverrideDetails, originalRequest.GroupConfiguration)
	}
	if details.IDTokenGeneration.ClaimsToAddOrOverride["department"] != "credit" {
		t.Error("unrelated ID token claim was not preserved")
	}
	if details.AccessTokenGeneration.ClaimsToAddOrOverride["tenant"] != "fincard" {
		t.Error("unrelated access token claim was not preserved")
	}
	if !reflect.DeepEqual(details.IDTokenGeneration.ClaimsToSuppress, originalIDSuppress) ||
		!reflect.DeepEqual(details.AccessTokenGeneration.ClaimsToSuppress, originalAccessSuppress) ||
		!reflect.DeepEqual(details.AccessTokenGeneration.ScopesToAdd, originalScopesToAdd) {
		t.Error("unrelated response settings were changed")
	}
	for _, claim := range append(details.IDTokenGeneration.ClaimsToSuppress, details.AccessTokenGeneration.ClaimsToSuppress...) {
		if claim == "cognito:groups" {
			t.Fatal("native cognito:groups must not be suppressed")
		}
	}
}

func TestTokenHandlerV2WireShape(t *testing.T) {
	t.Parallel()

	got, err := newHandler().Handle(context.Background(), fullEvent([]string{"customer"}))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	payload, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var wire map[string]interface{}
	if err := json.Unmarshal(payload, &wire); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	response := wire["response"].(map[string]interface{})
	details := response["claimsAndScopeOverrideDetails"].(map[string]interface{})
	idClaims := details["idTokenGeneration"].(map[string]interface{})["claimsToAddOrOverride"].(map[string]interface{})
	accessClaims := details["accessTokenGeneration"].(map[string]interface{})["claimsToAddOrOverride"].(map[string]interface{})
	groupOverride := details["groupOverrideDetails"].(map[string]interface{})
	if idClaims[groupsClaim] != "customer" || accessClaims[groupsClaim] != "customer" {
		t.Fatal("groups claim is not present in both V2_0 token sections")
	}
	if accessClaims[emailClaim] != "user@example.com" {
		t.Fatal("email claim is not present in the V2_0 access token section")
	}
	if !reflect.DeepEqual(groupOverride["groupsToOverride"], []interface{}{"customer"}) {
		t.Fatalf("groupOverrideDetails.groupsToOverride = %#v", groupOverride["groupsToOverride"])
	}
}

func newHandler() *TokenHandler {
	return NewTokenHandler(service.NewTokenService())
}

func fullEvent(groups []string) events.CognitoEventUserPoolsPreTokenGenV2_0 {
	preferredRole := "arn:aws:iam::123456789012:role/customer"
	return events.CognitoEventUserPoolsPreTokenGenV2_0{
		CognitoEventUserPoolsHeader: events.CognitoEventUserPoolsHeader{
			Version:       "2",
			TriggerSource: "TokenGeneration_Authentication",
			Region:        "ap-southeast-1",
			UserPoolID:    "ap-southeast-1_example",
			UserName:      "user-123",
			CallerContext: events.CognitoEventUserPoolsCallerContext{AWSSDKVersion: "test", ClientID: "client-123"},
		},
		Request: events.CognitoEventUserPoolsPreTokenGenRequestV2_0{
			UserAttributes: map[string]string{"sub": "user-123", "email": "user@example.com"},
			ClientMetadata: map[string]string{"source": "test"},
			Scopes:         []string{"openid", "email"},
			GroupConfiguration: events.GroupConfigurationV2_0{
				GroupsToOverride:   groups,
				IAMRolesToOverride: []string{preferredRole},
				PreferredRole:      &preferredRole,
			},
		},
		Response: events.CognitoEventUserPoolsPreTokenGenResponseV2_0{
			ClaimsAndScopeOverrideDetails: events.ClaimsAndScopeOverrideDetailsV2_0{
				IDTokenGeneration: events.IDTokenGenerationV2_0{
					ClaimsToAddOrOverride: map[string]interface{}{"department": "credit"},
					ClaimsToSuppress:      []string{"phone_number"},
				},
				AccessTokenGeneration: events.AccessTokenGenerationV2_0{
					ClaimsToAddOrOverride: map[string]interface{}{"tenant": "fincard"},
					ClaimsToSuppress:      []string{"device_key"},
					ScopesToAdd:           []string{"fincard/read"},
					ScopesToSuppress:      []string{"phone"},
				},
			},
		},
	}
}
