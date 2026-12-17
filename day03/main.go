package main

import (
	"context"
	"day02/service"
	"fmt"
	"log"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func initS3Client() *s3.Client {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("Load Failed to config: %v", err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String("http://localstack:4566")
		o.UsePathStyle = true
	})

	return client
}

func main() {
	S3Client := initS3Client()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello World")
	})

	handler := &service.S3Handler{
		Client: S3Client,
		Bucket: "day02-uploader",
	}

	mux.HandleFunc("GET /files", handler.ListFiles)
	mux.HandleFunc("GET /files/{id}", handler.GetFile)
	mux.HandleFunc("POST /files", handler.PostFile)
	mux.HandleFunc("DELETE /files/{id}", handler.DeleteFile)

	log.Println("Starting Server...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatalln(err)
	}

}
