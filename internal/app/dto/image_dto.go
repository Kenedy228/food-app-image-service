package dto

type ImageRequest struct {
	PathToFile string `json:"path_to_file"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Quality    int    `json:"quality"`
}

type ImageResponse struct {
	PathToFile string `json:"path_to_file"`
}
