package infra

import (
	"github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/infra/config"
	infralambda "github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/infra/lambda"
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscognito"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

type Resources struct {
	Function awslambda.Function
	UserPool awscognito.IUserPool
}

func CreateResources(scope constructs.Construct, cfg *config.CreatorConfig) *Resources {
	userPoolID := awscdk.NewCfnParameter(scope, jsii.String("CognitoUserPoolId"), &awscdk.CfnParameterProps{
		Type:        jsii.String("AWS::SSM::Parameter::Value<String>"),
		Default:     jsii.String(cfg.UserPoolParameterPath),
		Description: jsii.String("SSM parameter containing the existing FinCard Cognito User Pool ID"),
	})
	userPool := awscognito.UserPool_FromUserPoolId(
		scope,
		jsii.String("ExistingUserPool"),
		userPoolID.ValueAsString(),
	)
	function := infralambda.CreateFunction(scope, cfg)
	function.AddPermission(jsii.String("AllowCognitoInvocation"), &awslambda.Permission{
		Principal:     awsiam.NewServicePrincipal(jsii.String("cognito-idp.amazonaws.com"), nil),
		Action:        jsii.String("lambda:InvokeFunction"),
		SourceArn:     userPool.UserPoolArn(),
		SourceAccount: awscdk.Stack_Of(scope).Account(),
	})

	awscdk.NewCfnOutput(scope, jsii.String("FunctionName"), &awscdk.CfnOutputProps{
		Description: jsii.String("Pre Token Generation Lambda function name"),
		Value:       function.FunctionName(),
	})
	awscdk.NewCfnOutput(scope, jsii.String("FunctionArn"), &awscdk.CfnOutputProps{
		Description: jsii.String("Pre Token Generation Lambda function ARN"),
		Value:       function.FunctionArn(),
		ExportName:  jsii.String(cfg.AppName + "-arn-" + cfg.Environment),
	})

	return &Resources{Function: function, UserPool: userPool}
}
