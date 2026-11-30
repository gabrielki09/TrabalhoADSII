package filtersrequest

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"oriental-systems/internal/apperrors"
)

type FilterV1 struct {
	Field       string
	FilterType  string
	FilterValue *string
}

type FilterV1Request struct {
	PerPage       *int
	Relationships []string
	FiltersV1     []FilterV1
}

var (
	relationshipKey = regexp.MustCompile(`^relationships\[(\d+)\]$`)
	filterKey       = regexp.MustCompile(
		`^filtersV1\[(\d+)\]\[(field|filterType|filterValue)\]$`,
	)
)

func ParseFilterV1(
	r *http.Request,
	validFilterType func(string) bool,
) (FilterV1Request, apperrors.ValidationErrors) {
	request := FilterV1Request{}
	errors := apperrors.ValidationErrors{}
	query := r.URL.Query()

	if values, exists := query["per_page"]; exists {
		if len(values) != 1 {
			errors["per_page"] = append(
				errors["per_page"],
				"A quantidade por página deve ser um número inteiro.",
			)
		} else {
			perPage, err := strconv.Atoi(values[0])
			switch {
			case err != nil:
				errors["per_page"] = append(
					errors["per_page"],
					"A quantidade por página deve ser um número inteiro.",
				)
			case perPage < 1:
				errors["per_page"] = append(
					errors["per_page"],
					"A quantidade por página deve ser maior ou igual a 1.",
				)
			default:
				request.PerPage = &perPage
			}
		}
	}

	if _, exists := query["relationships"]; exists {
		errors["relationships"] = append(
			errors["relationships"],
			"Os relacionamentos devem ser enviados como uma lista.",
		)
	}

	if _, exists := query["filtersV1"]; exists {
		errors["filtersV1"] = append(
			errors["filtersV1"],
			"Os filtros devem ser enviados como uma lista.",
		)
	}

	type filterInput struct {
		filter   FilterV1
		hasField bool
		hasType  bool
	}

	relationships := make(map[int]string)
	filters := make(map[int]*filterInput)

	for key, values := range query {
		if key == "per_page" || key == "relationships" || key == "filtersV1" {
			continue
		}

		if matches := relationshipKey.FindStringSubmatch(key); matches != nil {
			index, _ := strconv.Atoi(matches[1])

			if len(values) != 1 {
				errors[key] = append(
					errors[key],
					"Um relacionamento deve ser um texto válido.",
				)
				continue
			}

			relationships[index] = values[0]
			continue
		}

		if matches := filterKey.FindStringSubmatch(key); matches != nil {
			index, _ := strconv.Atoi(matches[1])
			fieldName := matches[2]

			if len(values) != 1 {
				errors[key] = append(
					errors[key],
					"Um filtro deve conter apenas um valor por campo.",
				)
				continue
			}

			if filters[index] == nil {
				filters[index] = &filterInput{}
			}

			switch fieldName {
			case "field":
				filters[index].filter.Field = values[0]
				filters[index].hasField = true
			case "filterType":
				filters[index].filter.FilterType = values[0]
				filters[index].hasType = true
			case "filterValue":
				// Valor vazio equivale ao nullable do formulário.
				if values[0] != "" {
					value := values[0]
					filters[index].filter.FilterValue = &value
				}
			}

			continue
		}

		// No PHP, array:field,filterType,filterValue impede
		// outras chaves dentro de cada filtro.
		if strings.HasPrefix(key, "filtersV1[") {
			errors[key] = append(
				errors[key],
				"Campo não permitido no filtro.",
			)
		}
	}

	relationshipIndexes := make([]int, 0, len(relationships))
	for index := range relationships {
		relationshipIndexes = append(relationshipIndexes, index)
	}
	sort.Ints(relationshipIndexes)

	if len(relationships) > 100 {
		errors["relationships"] = append(
			errors["relationships"],
			"Não é permitido carregar mais de 100 relacionamentos.",
		)
	}

	for _, index := range relationshipIndexes {
		request.Relationships = append(
			request.Relationships,
			relationships[index],
		)
	}

	filterIndexes := make([]int, 0, len(filters))
	for index := range filters {
		filterIndexes = append(filterIndexes, index)
	}
	sort.Ints(filterIndexes)

	for _, index := range filterIndexes {
		input := filters[index]
		prefix := fmt.Sprintf("filtersV1.%d", index)

		if !input.hasField || strings.TrimSpace(input.filter.Field) == "" {
			errors[prefix+".field"] = append(
				errors[prefix+".field"],
				"O campo do filtro deve ser informado.",
			)
		}

		if !input.hasType || input.filter.FilterType == "" {
			errors[prefix+".filterType"] = append(
				errors[prefix+".filterType"],
				"O tipo de filtro deve ser informado.",
			)
		} else if !validFilterType(input.filter.FilterType) {
			errors[prefix+".filterType"] = append(
				errors[prefix+".filterType"],
				"O tipo de filtro deve ser um filtro válido.",
			)
		}

		request.FiltersV1 = append(request.FiltersV1, input.filter)
	}

	return request, errors
}
