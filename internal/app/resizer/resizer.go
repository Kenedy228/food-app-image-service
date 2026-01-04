package resizer

import "github.com/h2non/bimg"

type ImageResizer interface {
	ConvertToWEBP(image []byte, width, height, quality int) ([]byte, error)
}

type bimgImageResizer struct {
}

func NewImageResizer() ImageResizer {
	return &bimgImageResizer{}
}

func (r *bimgImageResizer) ConvertToWEBP(image []byte, width, height, quality int) ([]byte, error) {
	opts := bimg.Options{
		Width:   width,
		Height:  height,
		Quality: quality,
	}

	processed, err := bimg.NewImage(image).Process(opts)
	if err != nil {
		return nil, err
	}

	return bimg.NewImage(processed).Convert(bimg.WEBP)
}
