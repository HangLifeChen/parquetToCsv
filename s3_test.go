package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

// 配置结构体
type DownloadConfig struct {
	Bucket            string   // S3 bucket 名称
	Prefix            string   // S3 前缀路径
	LocalDir          string   // 本地下载目录
	IgnoreFolders     []string // 要忽略的文件夹列表（相对路径中的文件夹名）
	IgnoreFilePattern string   // 要忽略的文件模式（可选，支持通配符）
}

// 从环境变量加载忽略文件夹配置
func (d *DownloadConfig) loadIgnoreFolders() {
	d.IgnoreFolders = []string{
		"nebulai_II.open_compute_err_logs",
		"open_compute_user_finish_farm_tasks*",
		// 可以在这里添加更多要忽略的文件夹
	}
}

// 检查路径是否应该被忽略
func (d *DownloadConfig) shouldIgnorePath(relativePath string) bool {
	for _, folder := range d.IgnoreFolders {
		// 检查路径中是否包含要忽略的文件夹
		// 例如: /nebulai_II.open_compute_err_logs/1/file.parquet
		if strings.Contains(relativePath, "/"+folder+"/") ||
			strings.Contains(relativePath, folder+"/") {
			return true
		}
	}
	return false
}

// go test -v -timeout 15m -run TestS3DownloadServer
func TestS3DownloadServer(t *testing.T) {
	// 加载 .env 文件
	if err := godotenv.Load(); err != nil {
		t.Logf("警告: 无法加载 .env 文件: %v", err)
	}

	// 下载配置
	downloadCfg := DownloadConfig{
		Bucket:   "nebulai-agent-hub-lab",
		Prefix:   "nebulai330/nebulaiport2/nebulai_II",
		LocalDir: "/Volumes/Untitled/nebulaiII",
	}
	downloadCfg.loadIgnoreFolders()
	t.Logf("忽略文件夹列表: %v", downloadCfg.IgnoreFolders)

	// 创建一个带有10分钟超时的 context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// 加载 AWS 配置，显式指定 region
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("us-east-1"), // 根据你的 S3 bucket 所在区域修改
	)
	if err != nil {
		t.Fatalf("无法加载 AWS 配置: %v", err)
	}

	// 创建 S3 客户端
	client := s3.NewFromConfig(cfg)

	// 创建本地目录
	// if err := os.MkdirAll(downloadCfg.LocalDir, 0755); err != nil {
	// 	t.Fatalf("无法创建本地目录: %v", err)
	// }

	// 列出 S3 文件夹中的所有对象
	listInput := &s3.ListObjectsV2Input{
		Bucket: aws.String(downloadCfg.Bucket),
		Prefix: aws.String(downloadCfg.Prefix),
	}

	fmt.Printf("正在列出 S3 路径: s3://%s/%s\n", downloadCfg.Bucket, downloadCfg.Prefix)

	paginator := s3.NewListObjectsV2Paginator(client, listInput)

	downloadedCount := 0
	skippedCount := 0
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			t.Fatalf("列出对象失败: %v", err)
		}

		for _, obj := range page.Contents {
			// 跳过目录（以 / 结尾的对象）
			if strings.HasSuffix(*obj.Key, "/") {
				continue
			}

			// 计算本地文件路径
			relativePath := strings.TrimPrefix(*obj.Key, downloadCfg.Prefix)
			if relativePath == "" {
				continue
			}

			// 检查是否应该忽略该路径
			if downloadCfg.shouldIgnorePath(relativePath) {
				skippedCount++
				fmt.Printf("跳过 (忽略文件夹): %s\n", *obj.Key)
				continue
			}

			localFilePath := filepath.Join(downloadCfg.LocalDir, relativePath)

			// 创建本地子目录（如果需要）
			localFileDir := filepath.Dir(localFilePath)
			if err := os.MkdirAll(localFileDir, 0755); err != nil {
				t.Errorf("无法创建本地子目录 %s: %v", localFileDir, err)
				continue
			}

			// 下载文件
			fmt.Printf("正在下载: %s -> %s\n", *obj.Key, localFilePath)
			err := downloadFile(ctx, client, downloadCfg.Bucket, *obj.Key, localFilePath)
			if err != nil {
				t.Errorf("下载文件 %s 失败: %v", *obj.Key, err)
				continue
			}
			downloadedCount++
		}
	}

	fmt.Printf("\n下载完成! 共下载 %d 个文件，跳过 %d 个文件到 %s 目录\n", downloadedCount, skippedCount, downloadCfg.LocalDir)
}

func downloadFile(ctx context.Context, client *s3.Client, bucket, key, localPath string) error {
	// 创建 GetObject 请求
	input := &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}
	// 获取对象
	result, err := client.GetObject(ctx, input)
	if err != nil {
		return fmt.Errorf("获取对象失败: %w", err)
	}
	defer result.Body.Close()
	// 创建本地文件
	file, err := os.Create(localPath)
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
