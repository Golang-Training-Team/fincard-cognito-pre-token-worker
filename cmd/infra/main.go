package main

import (
	"fmt"
	"os"

	infrastack "github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/infra/stack"
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/jsii-runtime-go"
)

func main() {
	defer jsii.Close()

	app := awscdk.NewApp(nil)
	environment := contextEnvironment(app)
	infrastack.CreateStack(app, "FincardCognitoPreTokenWorker", &awscdk.StackProps{
		StackName: jsii.String("fincard-cognito-pre-token-worker-" + environment),
		Env: &awscdk.Environment{
			Account: optionalString(os.Getenv("CDK_DEFAULT_ACCOUNT")),
			Region:  optionalString(os.Getenv("CDK_DEFAULT_REGION")),
		},
	})
	app.Synth(nil)
}

func contextEnvironment(app awscdk.App) string {
	value := app.Node().TryGetContext(jsii.String("environment"))
	environment, ok := value.(string)
	if !ok || (environment != "dev" && environment != "prod") {
		panic(fmt.Sprintf("CDK context environment must be dev or prod, got %q", environment))
	}
	return environment
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return jsii.String(value)
}
