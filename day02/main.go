package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type S3Handler struct {
	Client *s3.Client
	Bucket string
}

var ErrBucketNotFound = errors.New("指定されたバケットは存在しません。")
var ErrServer = errors.New("システムでエラーが発生しました。")

func (h *S3Handler) ListFiles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	output, err := h.Client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: aws.String(h.Bucket),
	})

	var noSuchBucket *types.NoSuchBucket

	if errors.As(err, &noSuchBucket) {
		log.Println(err)
		http.Error(w, ErrBucketNotFound.Error(), http.StatusNotFound)
		return
	}

	type fileType struct {
		Key  *string
		Size *int64
	}

	filesRes := make([]fileType, 0, len(output.Contents))

	for _, obj := range output.Contents {
		filesRes = append(filesRes, fileType{
			Key:  obj.Key,
			Size: obj.Size,
		})
	}

	jsonData, err := json.Marshal(filesRes)

	if err != nil {
		log.Println(err)
		http.Error(w, ErrServer.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(jsonData)
}

func (h *S3Handler) PostFile(w http.ResponseWriter, r *http.Request) {
	file, handler, err := r.FormFile("file")

	if err != nil {
		log.Println(err)
		http.Error(w, ErrServer.Error(), http.StatusInternalServerError)
		return
	}
	fileName := handler.Filename
	defer file.Close()

	uploader := transfermanager.New(h.Client, func(o *transfermanager.Options) {
	})

	result, err := uploader.UploadObject(context.TODO(), &transfermanager.UploadObjectInput{
		Bucket:      &h.Bucket,
		Body:        file,
		IfNoneMatch: aws.String("*"),
		Key:         aws.String("uploads/" + fileName),
	})

	if err != nil {
		log.Println(err)
		http.Error(w, ErrServer.Error(), http.StatusInternalServerError)
		return
	}

	res := map[string]string{
		"Key": *result.Location,
	}

	jsonData, err := json.Marshal(res)

	if err != nil {
		log.Println(err)
		http.Error(w, ErrServer.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(jsonData)

}

func main() {
	S3Client := initS3Client()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello World")
	})

	handler := &S3Handler{
		Client: S3Client,
		Bucket: "day02-uploader",
	}

	mux.HandleFunc("GET /files", handler.ListFiles)
	mux.HandleFunc("POST /files", handler.PostFile)

	log.Println("Starting Server...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatalln(err)
	}

}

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
