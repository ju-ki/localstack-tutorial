package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello World")
	})

	mux.HandleFunc("GET /files", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello Files")
	})

	contens := initS3Client()

	for _, obj := range contens {
		log.Printf("key=%s size=%d", aws.ToString(obj.Key), *obj.Size)
	}

	log.Println("Starting Server...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatalln(err)
	}

}

func initS3Client() []types.Object {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("Load Failed to config: %v", err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String("http://localstack:4566")
		o.UsePathStyle = true
	})

	output, err := client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: aws.String("day02-uploader"),
	})

	if err != nil {
		log.Fatalf("Load init s3: %v", err)
	}

	return output.Contents
}
