package categoriesrequest

import (
	"fmt"
	"oriental-systems/internal/apperrors"
	mxl "oriental-systems/internal/constants/max_len"
	"strings"
	"unicode/utf8"
)

type CategoryRequest struct {
	Name string `json:"name" validate:"required"`
}

func (p CategoryRequest) Validated() apperrors.ValidationErrors {
	errors := apperrors.ValidationErrors{}

	name := strings.TrimSpace(p.Name)
	if name == "" {
		errors["name"] = append(errors["name"], "O nome da categoria é obrigatório.")
	} else if utf8.RuneCountInString(name) > mxl.MAX_LEN_100 {
		errors["name"] = append(
			errors["name"],
			fmt.Sprintf("O nome da categoria deve ter no máximo %d caracteres.",
				mxl.MAX_LEN_100,
			),
		)

	}
	return errors
}
