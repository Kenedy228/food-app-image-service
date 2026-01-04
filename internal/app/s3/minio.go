package storage

import (
	"bytes"
	"context"
	"io"
	"log"
	"time"

	"github.com/Kenedy228/food-app-image-service/pkg/consts"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type minioStorage struct {
	client *minio.Client
}

func NewMinioStorage(endpoint, accessKeyID, secretAccessKey string, useSSL bool) (Storage, error) {
	client, err := minio.New(
		endpoint,
		&minio.Options{
			Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
			Secure: useSSL,
		},
	)
	if err != nil {
		return nil, err
	}

	storage := &minioStorage{
		client: client,
	}

	return storage, nil
}

func (s *minioStorage) EnsureBucketExists(bucketName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*consts.TimeoutStorage)
	defer cancel()

	exists, err := s.client.BucketExists(ctx, bucketName)
	if err != nil {
		return err
	}

	if !exists {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*consts.TimeoutStorage)
		defer cancel()

		err := s.client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return err
		}
	}

	log.Printf("Successfully ensured that bucket %s exists\n", bucketName)

	return nil
}

func (s *minioStorage) UploadObject(bucketName, fileName string, contents []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*consts.TimeoutStorage)
	defer cancel()

	r := bytes.NewReader(contents)

	uploadInfo, err := s.client.PutObject(ctx, bucketName, fileName, r, int64(len(contents)), minio.PutObjectOptions{
		ContentType: "application/octet-stream",
	})

	if err != nil {
		return err
	}

	log.Printf("Successfully uploaded bytes: %d\n", uploadInfo.Size)
	return nil
}

func (s *minioStorage) GetObject(bucketName, fileName string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*consts.TimeoutStorage)
	defer cancel()

	obj, err := s.client.GetObject(ctx, bucketName, fileName, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}

	defer func() {
		err := obj.Close()
		if err != nil {
			log.Printf("%s : %s", err, "Failed to close object")
		}
	}()

	contents, err := io.ReadAll(obj)

	log.Printf("Successfully downloaded file %s from bucket %s\n", fileName, bucketName)

	return contents, nil
}

func (s *minioStorage) DeleteObject(bucketName, fileName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*consts.TimeoutStorage)
	defer cancel()

	err := s.client.RemoveObject(ctx, bucketName, fileName, minio.RemoveObjectOptions{})

	if err != nil {
		return err
	}

	log.Printf("Successfully delete %s from bucket %s", fileName, bucketName)
	return nil
}
