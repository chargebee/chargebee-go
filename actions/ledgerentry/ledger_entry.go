package ledgerentry

import (
	"fmt"
	"github.com/chargebee/chargebee-go/v3"
	"github.com/chargebee/chargebee-go/v3/models/ledgerentry"
)

func ListLedgerEntries(params *ledgerentry.ListLedgerEntriesRequestParams) chargebee.ListRequest {
	return chargebee.SendList("GET", fmt.Sprintf("/ledger_entries"), params)
}
