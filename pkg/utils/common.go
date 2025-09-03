package utils

import (
	"cloud/pkg/logging"
	"fmt"
)

func HandleErr(err error) {
	if err != nil {
		logger := logging.GetLogger()
		logger.SetLevel("ERROR")
		info := fmt.Sprintf("Err: %s", err)
		logger.Error(info)
		panic(err)
		return
	}
}
