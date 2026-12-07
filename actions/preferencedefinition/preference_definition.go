package preferencedefinition

import (
	"fmt"
	"github.com/chargebee/chargebee-go/v3"
	"github.com/chargebee/chargebee-go/v3/models/preferencedefinition"
)

func ListDefinitions(params *preferencedefinition.ListDefinitionsRequestParams) chargebee.ListRequest {
	return chargebee.SendList("GET", fmt.Sprintf("/preferences/definitions"), params)
}
