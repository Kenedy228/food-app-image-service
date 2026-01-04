package handler

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/Kenedy228/food-app-image-service/internal/app/dto"
	"github.com/Kenedy228/food-app-image-service/internal/app/resizer"
	storage "github.com/Kenedy228/food-app-image-service/internal/app/s3"
	"github.com/Kenedy228/food-app-image-service/pkg/consts"
)

func HandlerImageConvert(s3 storage.Storage, publicBucketName, privateBucketName string, imageResizer resizer.ImageResizer) func(req *dto.ImageRequest) consts.Acktype {
	return func(req *dto.ImageRequest) consts.Acktype {
		fileContents, err := s3.GetObject(privateBucketName, req.PathToFile)
		if err != nil {
			log.Printf("%s : %s", err, fmt.Sprintf("Cannot get file in bucket %s by path %s", privateBucketName, req.PathToFile))
			return consts.NackRequeue
		}

		convertedImageContents, err := imageResizer.ConvertToWEBP(fileContents, req.Width, req.Height, req.Quality)
		if err != nil {
			log.Printf("%s : %s", err, "Cannot convert file to WEBP")
			return consts.NackDiscard
		}

		pathsParts := strings.Split(req.PathToFile, ".")

		if len(pathsParts) != 2 {
			return consts.NackDiscard
		}

		prefixParts := strings.Split(pathsParts[0], "_version")
		var nextVersion int

		if len(prefixParts) != 2 {
			return consts.NackDiscard
		}

		nextVersion, err = strconv.Atoi(prefixParts[1])
		if err != nil {
			nextVersion = 0
		}
		newFilePath := fmt.Sprintf("%s_version%d.%s", prefixParts[0], nextVersion, "webp")

		err = s3.UploadObject(publicBucketName, newFilePath, convertedImageContents)
		if err != nil {
			log.Printf("%s : %s", err, "Cannot upload file")
			return consts.NackRequeue
		}

		return consts.Ack
	}
}
