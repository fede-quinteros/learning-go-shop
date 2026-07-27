package providers

import (
	"context"
	"mime/multipart"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	appConfig "github.com/fede-quinteros/learning-go-shop/internal/config"
)

type S3Provider struct {
	s3Client *s3.Client
	uploader *transfermanager.Client
	bucket   string
	endpoint string
}

func NewS3Provider(cfg *appConfig.Config) *S3Provider {
	awsConfig, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(cfg.AWS.Region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.AWS.AccessKeyID,
			cfg.AWS.SecretAccessKey,
			"",
		)),
	)
	if err != nil {
		panic("Failed to create AWS config " + err.Error())
	}

	// Configure for localstack
	client := s3.NewFromConfig(awsConfig, func(options *s3.Options) {
		if cfg.AWS.S3Endpoint != "" {
			options.BaseEndpoint = aws.String(cfg.AWS.S3Endpoint)
			options.UsePathStyle = true
		}
	})

	return &S3Provider{
		s3Client: client,
		uploader: transfermanager.New(client),
		bucket:   cfg.AWS.S3Bucket,
		endpoint: cfg.AWS.S3Endpoint,
	}
}

func (s *S3Provider) UploadFile(file *multipart.FileHeader, path string) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	result, err := s.uploader.UploadObject(context.TODO(), &transfermanager.UploadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(path),
		Body:   src,
	})
	if err != nil {
		return "", err
	}

	return *result.Key, err
}

func (s *S3Provider) DeleteFile(path string) error {
	_, err := s.s3Client.DeleteObject(context.TODO(), &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(strings.TrimPrefix(path, "/")),
	})

	return err
}
