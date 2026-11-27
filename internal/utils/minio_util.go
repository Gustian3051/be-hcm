package utils

import (
	"context"
	"fmt"
	"humadify/config"
	"humadify/database"
	"log"
	"mime/multipart"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

type MinioUploadResult struct {
	ObjectName  string
	URL         string
	Size        int64
	ContentType string
}

// UniqueObjectName returns a new object key under prefix, keeping only the
// extension of the client file name, so uploads never overwrite each other.
func UniqueObjectName(prefix, fileName string) string {
	return prefix + "/" + uuid.NewString() + strings.ToLower(path.Ext(fileName))
}

func UploadFileToMinio(ctx context.Context, fileHeader *multipart.FileHeader, objectPath string) (*MinioUploadResult, error) {

	file, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	contentType, err := detectUploadType(fileHeader, file)
	if err != nil {
		return nil, err
	}

	info, err := database.MinioClient.PutObject(
		ctx,
		config.Cfg.MinioBucket,
		objectPath,
		file,
		fileHeader.Size,
		minio.PutObjectOptions{
			ContentType: contentType,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to upload to minio: %w", err)
	}

	fileURL := fmt.Sprintf(
		"%s/%s/%s",
		config.Cfg.MinioPublicURL,
		config.Cfg.MinioBucket,
		objectPath,
	)

	return &MinioUploadResult{
		ObjectName:  objectPath,
		URL:         fileURL,
		Size:        info.Size,
		ContentType: contentType,
	}, nil
}

func GeneratePresignedURL(ctx context.Context, objectName string, expiry time.Duration) (string, error) {
	reqParams := url.Values{}
	presignedURL, err := database.MinioClient.PresignedGetObject(
		ctx,
		config.Cfg.MinioBucket,
		objectName,
		expiry,
		reqParams,
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned url: %w", err)
	}
	return presignedURL.String(), nil
}

func DeleteFileFromMinio(ctx context.Context, objectName string) error {
	minioClient := database.MinioClient
	if minioClient == nil {
		return fmt.Errorf("minio client not initialized")
	}

	bucket := config.Cfg.MinioBucket
	if bucket == "" {
		bucket = "uploads"
	}

	log.Printf("[INFO] Deleting object from MinIO: bucket=%s, object=%s", bucket, objectName)

	err := minioClient.RemoveObject(ctx, bucket, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete object from MinIO: %w", err)
	}

	log.Printf("[INFO] Successfully deleted object from MinIO: %s", objectName)
	return nil
}
