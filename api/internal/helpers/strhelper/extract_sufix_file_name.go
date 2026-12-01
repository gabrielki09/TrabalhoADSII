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

	strExtension := strings.ToLower(strings.TrimPrefix(filepath.Ext(fileName), "."))

	logger.Info("Extensão extraida:", "strExtension", strExtension)

	if strExtension == "" {
		logger.Error("Extensão do arquivo não informada", nil)
		return ""
	}

	logger.Info("Extensão a ser retornada:", "strExtension", strExtension)
	switch strExtension {
	case "jpeg":
		return productmodel.JPEG

	case "png":
		return productmodel.PNG

	default:
		return ""
	}
}
