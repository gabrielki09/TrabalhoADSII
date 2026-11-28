package attributedefinitionmapper

import (
	attributedefinitionresponse "oriental-systems/internal/http/response/attribute_definitions"
	attributedefinitionmodel "oriental-systems/models/attribute_definition"
)

func ToAttributeDefinitionResponse(a attributedefinitionmodel.AttributeDefinitionModel) attributedefinitionresponse.AttributeDefinitionResponse {
	return attributedefinitionresponse.AttributeDefinitionResponse{
		ID:         a.ID,
		CategoryID: a.CategoryID,
		ProductID:  a.ProductID,
		Name:       a.Name,
		Key:        a.Key,
		DataType:   a.DataType,
		CreatedAt:  a.CreatedAt,
		UpdatedAt:  a.UpdatedAt,
		DeletedAt:  a.DeletedAt,
	}
}

func ToAttributeDefinitionResponseList(attributeDefinitionList []attributedefinitionmodel.AttributeDefinitionModel) []attributedefinitionresponse.AttributeDefinitionResponse {
	attributeDefinitionResponse := make([]attributedefinitionresponse.AttributeDefinitionResponse, 0, len(attributeDefinitionList))

	for _, a := range attributeDefinitionList {
		attributeDefinitionResponse = append(attributeDefinitionResponse, ToAttributeDefinitionResponse(a))
	}

	return attributeDefinitionResponse
}
