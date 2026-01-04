package storage

type Storage interface {
	EnsureBucketExists(bucketName string) error
	UploadObject(bucketName, fileName string, contents []byte) error
	GetObject(bucketName, fileName string) ([]byte, error)
	DeleteObject(bucketName, fileName string) error
}
