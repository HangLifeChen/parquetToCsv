package server

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type ossServer struct {
	Bucket   string // S3 bucket 名称
	Prefix   string // S3 前缀路径
	LocalDir string // 本地下载目录
	client   *s3.Client
}

func NewOssServer(client *s3.Client) *ossServer {
	return &ossServer{
		client: client,
	}
}

func (s *ossServer) GetPaginator() *s3.ListObjectsV2Paginator {
	// 列出 S3 文件夹中的所有对象
	listInput := &s3.ListObjectsV2Input{
		Bucket: aws.String(s.Bucket),
		Prefix: aws.String(s.Prefix),
	}

	return s3.NewListObjectsV2Paginator(s.client, listInput)
}

func (s *ossServer) SetPrefix(prefix string) *ossServer {
	s.Prefix = prefix
	return s
}
func (s *ossServer) SetBucket(bucket string) *ossServer {
	s.Bucket = bucket
	return s
}

func (s *ossServer) SetLocalDir(localDir string) *ossServer {
	s.LocalDir = localDir
	return s
}

func (s *ossServer) DownloadFile(ctx context.Context, key, relativePath string) error {
	// 创建 GetObject 请求
	input := &s3.GetObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	}
	// 获取对象
	result, err := s.client.GetObject(ctx, input)
	if err != nil {
		return fmt.Errorf("获取对象失败: %w", err)
	}
	defer result.Body.Close()
	// 创建本地文件
	file, err := os.Create(filepath.Join(s.LocalDir, relativePath))
	if err != nil {
		return fmt.Errorf("创建本地文件失败: %w", err)
	}
	defer file.Close()
	// 将 S3 对象内容写入本地文件
	_, err = io.Copy(file, result.Body)
	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}
