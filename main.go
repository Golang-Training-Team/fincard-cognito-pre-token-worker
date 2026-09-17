package main

import (
	"github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/handler"
	"github.com/Golang-Training-Team/fincard-cognito-pre-token-worker/internal/service"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	tokenService := service.NewTokenService()
	tokenHandler := handler.NewTokenHandler(tokenService)

	lambda.Start(tokenHandler.Handle)
}
