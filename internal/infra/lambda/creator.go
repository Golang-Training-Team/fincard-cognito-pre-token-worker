package lambda

import (
	"github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/infra/config"
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func CreateFunction(scope constructs.Construct, cfg *config.CreatorConfig) awslambda.Function {
	return awslambda.NewFunction(scope, jsii.String("PreTokenFunction"), &awslambda.FunctionProps{
		FunctionName: jsii.String(cfg.AppName + "-" + cfg.Environment),
		Runtime:      awslambda.Runtime_PROVIDED_AL2023(),
		Architecture: awslambda.Architecture_X86_64(),
		Handler:      jsii.String("bootstrap"),
		Code:         awslambda.Code_FromAsset(jsii.String(cfg.AssetPath), nil),
		MemorySize:   jsii.Number(128),
		Timeout:      awscdk.Duration_Seconds(jsii.Number(5)),
		Description:  jsii.String("Copies Cognito groups into the groups token claim"),
	})
}
