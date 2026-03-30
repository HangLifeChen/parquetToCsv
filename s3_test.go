package main

import (
	"context"
	"fmt"
	"go_code/parquetToCsv/server"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

// 配置结构体

// go test -v -timeout 15m -run TestS3DownloadServer
// AmazonS3FullAccess
func TestS3DownloadServer(t *testing.T) {
	ctx := context.Background()
	// 加载 .env 文件
	if err := godotenv.Load(); err != nil {
		t.Logf("警告: 无法加载 .env 文件: %v", err)
	}
	// 加载 AWS 配置，显式指定 region
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("us-east-1"), // 根据你的 S3 bucket 所在区域修改
	)
	if err != nil {
		t.Fatalf("无法加载 AWS 配置: %v", err)
	}
	// 创建 S3 客户端
	client := s3.NewFromConfig(cfg)

	s := server.NewOssServer(client).
		SetBucket("nebulai-agent-hub-lab").
		SetPrefix("nebulai330/nebulaiport2/nebulai_II").
		SetLocalDir("/Volumes/Untitled/nebulaiII")
	f := server.NewfileServer()
	f.LoadIgnoreFolders()
	t.Logf("忽略文件夹列表: %v", f.IgnoreFolders)

	// 创建本地目录
	// if err := os.MkdirAll(s.LocalDir, 0755); err != nil {
	// 	t.Fatalf("无法创建本地目录: %v", err)
	// }

	// 列出 S3 文件夹中的所有对象

	paginator := s.GetPaginator()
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
			relativePath := strings.TrimPrefix(*obj.Key, s.Prefix)
			if relativePath == "" {
				continue
			}

			// 检查是否应该忽略该路径
			if f.ShouldIgnorePath(relativePath) {
				skippedCount++
				fmt.Printf("跳过 (忽略文件夹): %s\n", *obj.Key)
				continue
			}
			localFilePath := filepath.Join(s.LocalDir, relativePath)

			// 检查本地文件是否已存在
			if _, err := os.Stat(localFilePath); err == nil {
				skippedCount++
				fmt.Printf("跳过 (文件已存在): %s\n", localFilePath)
				continue
			}

			// 创建本地子目录（如果需要）
			localFileDir := filepath.Dir(localFilePath)
			if err := os.MkdirAll(localFileDir, 0755); err != nil {
				t.Errorf("无法创建本地子目录 %s: %v", localFileDir, err)
				continue
			}

			// 下载文件
			fmt.Printf("正在下载: %s -> %s\n", *obj.Key, localFilePath)
			err := s.DownloadFile(ctx, *obj.Key, relativePath)
			if err != nil {
				t.Errorf("下载文件 %s 失败: %v", *obj.Key, err)
				continue
			}
			downloadedCount++
		}
	}
	fmt.Printf("\n下载完成! 共下载 %d 个文件，跳过 %d 个文件到 %s 目录\n", downloadedCount, skippedCount, s.LocalDir)
}
