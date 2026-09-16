package config

import (
	"fmt"

	"github.com/aws/constructs-go/constructs/v10"
)

const defaultAssetPath = "dist/function.zip"

type CreatorConfig struct {
	AppName               string
	Environment           string
	AssetPath             string
	UserPoolParameterPath string
}

func NewCreatorConfig(scope constructs.Construct) *CreatorConfig {
	environment := requiredContextString(scope, "environment")
	if environment != "dev" && environment != "prod" {
		panic(fmt.Sprintf("CDK context environment must be dev or prod, got %q", environment))
	}

	assetPath := optionalContextString(scope, "assetPath", defaultAssetPath)
	return &CreatorConfig{
		AppName:               "fincard-cognito-pre-token-worker",
		Environment:           environment,
		AssetPath:             assetPath,
		UserPoolParameterPath: fmt.Sprintf("/fincard/%s/cognito/user_pool_id", environment),
	}
}

func requiredContextString(scope constructs.Construct, key string) string {
	value := scope.Node().TryGetContext(&key)
	text, ok := value.(string)
	if !ok || text == "" {
		panic(fmt.Sprintf("missing required CDK context %q", key))
	}
	return text
}

func optionalContextString(scope constructs.Construct, key, fallback string) string {
	value := scope.Node().TryGetContext(&key)
	if text, ok := value.(string); ok && text != "" {
		return text
	}
	return fallback
}
