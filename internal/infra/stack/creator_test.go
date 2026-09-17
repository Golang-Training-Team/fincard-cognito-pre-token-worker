package stack

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/assertions"
	"github.com/aws/jsii-runtime-go"
)

func TestWorkerStack(t *testing.T) {
	assetPath := filepath.Join(t.TempDir(), "function.zip")
	if err := os.WriteFile(assetPath, []byte("test asset"), 0o600); err != nil {
		t.Fatalf("write test asset: %v", err)
	}

	app := awscdk.NewApp(nil)
	app.Node().SetContext(jsii.String("environment"), "dev")
	app.Node().SetContext(jsii.String("assetPath"), assetPath)
	workerStack := CreateStack(app, "TestStack", &awscdk.StackProps{
		Env: &awscdk.Environment{
			Account: jsii.String("123456789012"),
			Region:  jsii.String("ap-southeast-1"),
		},
	})
	template := assertions.Template_FromStack(workerStack, nil)

	template.ResourceCountIs(jsii.String("AWS::Lambda::Function"), jsii.Number(1))
	template.ResourceCountIs(jsii.String("AWS::Lambda::Permission"), jsii.Number(1))
	template.ResourceCountIs(jsii.String("AWS::Cognito::UserPool"), jsii.Number(0))
	template.ResourceCountIs(jsii.String("AWS::DynamoDB::Table"), jsii.Number(0))
	template.ResourceCountIs(jsii.String("AWS::ApiGatewayV2::Api"), jsii.Number(0))
	template.ResourceCountIs(jsii.String("AWS::ECS::Service"), jsii.Number(0))

	template.HasParameter(jsii.String("CognitoUserPoolId"), map[string]interface{}{
		"Type":    "AWS::SSM::Parameter::Value<String>",
		"Default": "/fincard/dev/cognito/user_pool_id",
	})
	template.HasResourceProperties(jsii.String("AWS::Lambda::Function"), map[string]interface{}{
		"FunctionName":  "fincard-cognito-pre-token-worker-dev",
		"Handler":       "bootstrap",
		"MemorySize":    float64(128),
		"Runtime":       "provided.al2023",
		"Timeout":       float64(5),
		"Architectures": []interface{}{"x86_64"},
	})
	template.HasResourceProperties(jsii.String("AWS::Lambda::Permission"), map[string]interface{}{
		"Action":        "lambda:InvokeFunction",
		"Principal":     "cognito-idp.amazonaws.com",
		"SourceAccount": "123456789012",
		"SourceArn": assertions.Match_ObjectLike(&map[string]interface{}{
			"Fn::Join": assertions.Match_AnyValue(),
		}),
	})
	template.HasOutput(jsii.String("FunctionName"), map[string]interface{}{})
	template.HasOutput(jsii.String("FunctionArn"), map[string]interface{}{
		"Export": map[string]interface{}{
			"Name": "fincard-cognito-pre-token-worker-arn-dev",
		},
	})
}
