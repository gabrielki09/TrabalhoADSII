package strhelper

import (
	"oriental-systems/internal/logger"
	productmodel "oriental-systems/models/product"
	"path/filepath"
	"strings"
)

func GetSufixFileName(fileName string) productmodel.ProductImageTypes {
	logger.Info("GetSufixFileName - called")
	logger.Info("Parametro recebido:", "fileName", fileName)

	var extension productmodel.ProductImageTypes
	strExtension := strings.TrimPrefix(filepath.Ext(fileName), ".")

	logger.Info("Extensão extraida:", "strExtension", strExtension)

	if strExtension == "" {
		logger.Error("Extensão do arquivo não informada", nil)
		return ""
	}

	extension = productmodel.ProductImageTypes(strExtension)

	logger.Info("Extensão a ser retornada:", "extension", extension)
	switch extension {
	case productmodel.JPEG,
		productmodel.PNG:

		return extension

	default:
		return ""
	}
}
