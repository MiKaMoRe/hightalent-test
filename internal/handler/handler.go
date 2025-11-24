package handler

import (
	"fmt"
	"strconv"

	"github.com/MiKaMoRe/hightalent-test/internal/logger"
)

func pathValuesUint(key string) (uint, error) {
	if key == "" {
		return 0, fmt.Errorf("failed parse path value")
	}
	value, err := strconv.ParseUint(key, 10, 64)
	if err != nil {
		logger.Error("Error while parsing path value to uint")
		return 0, err
	}

	return uint(value), nil
}
