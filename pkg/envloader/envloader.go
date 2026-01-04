package envloader

import (
	"os"
	"strconv"
)

func GetEnvAsString(key, defaultValue string) string {
	val := os.Getenv(key)
	if len(val) == 0 {
		return defaultValue
	}

	return val
}

func GetEnvAsInt(key string, defaultValue int) int {
	val := os.Getenv(key)
	if len(val) == 0 {
		return defaultValue
	}

	converted, err := strconv.Atoi(val)
	if err != nil {
		return defaultValue
	}

	return converted
}

func GetEnvAsBool(key string, defaultValue bool) bool {
	val := os.Getenv(key)
	if len(val) == 0 {
		return defaultValue
	}

	converted, err := strconv.ParseBool(val)
	if err != nil {
		return defaultValue
	}

	return converted
}
