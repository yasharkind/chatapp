package service

import (
	"context"
	"strings"

	"chatapp/base/appconfig"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Service interface {
	ListDir(path string) ([]string, error)
}

type s3Service struct {
	client *s3.Client
	bucket string
}

func (s *s3Service) ListDir(path string) ([]string, error) {
	prefix := strings.TrimPrefix(path, "/")
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	input := &s3.ListObjectsV2Input{
		Bucket:    aws.String(s.bucket),
		Prefix:    aws.String(prefix),
		Delimiter: aws.String("/"),
	}

	var dirs []string
	paginator := s3.NewListObjectsV2Paginator(s.client, input)
	for paginator.HasMorePages() {
		result, err := paginator.NextPage(context.TODO())
		if err != nil {
			return nil, err
		}

		for _, cp := range result.CommonPrefixes {
			name := strings.TrimPrefix(aws.ToString(cp.Prefix), prefix)
			name = strings.TrimSuffix(name, "/")
			if name != "" {
				dirs = append(dirs, name)
			}
		}

		for _, obj := range result.Contents {
			key := aws.ToString(obj.Key)
			relative := strings.TrimPrefix(key, prefix)
			name := strings.TrimSuffix(relative, "/")
			if name != "" {
				dirs = append(dirs, name)
			}
		}
	}

	return dirs, nil
}

func NewS3Service(config *appconfig.Config) S3Service {
	s3cfg := config.S3

	awsCfg := aws.Config{
		Region:      s3cfg.Region,
		Credentials: credentials.NewStaticCredentialsProvider(s3cfg.AccessKey, s3cfg.SecretKey, ""),
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if s3cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(s3cfg.Endpoint)
		}
		o.UsePathStyle = true
	})

	return &s3Service{
		client: client,
		bucket: s3cfg.Bucket,
	}
}
