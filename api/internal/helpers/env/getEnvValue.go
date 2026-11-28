package envhelper

import (
	"fmt"
	"os"
)

func GetEnvValue(key string) (string, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return "", fmt.Errorf("chave não localizada ou não definida: %s", key)
	}

	return value, nil
}
