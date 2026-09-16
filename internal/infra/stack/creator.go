package stack

import (
	"github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/infra"
	"github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/infra/config"
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func CreateStack(scope constructs.Construct, id string, props *awscdk.StackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, jsii.String(id), props)
	cfg := config.NewCreatorConfig(stack)
	infra.CreateResources(stack, cfg)

	awscdk.Tags_Of(stack).Add(jsii.String("Project"), jsii.String("fincard"), nil)
	awscdk.Tags_Of(stack).Add(jsii.String("Environment"), jsii.String(cfg.Environment), nil)
	return stack
}
