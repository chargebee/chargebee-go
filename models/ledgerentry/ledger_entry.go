package ledgerentry

import (
	"github.com/chargebee/chargebee-go/v3/enum"
	"github.com/chargebee/chargebee-go/v3/filter"
	ledgerEntryEnum "github.com/chargebee/chargebee-go/v3/models/ledgerentry/enum"
)

type LedgerEntry struct {
	Id                     string                      `json:"id"`
	SubscriptionId         string                      `json:"subscription_id"`
	UnitId                 string                      `json:"unit_id"`
	UnitType               ledgerEntryEnum.UnitType    `json:"unit_type"`
	AccountType            ledgerEntryEnum.AccountType `json:"account_type"`
	Amount                 string                      `json:"amount"`
	GrantBlockStartBalance string                      `json:"grant_block_start_balance"`
	GrantBlockEndBalance   string                      `json:"grant_block_end_balance"`
	AccountStartBalance    string                      `json:"account_start_balance"`
	AccountEndBalance      string                      `json:"account_end_balance"`
	Type                   enum.Type                   `json:"type"`
	LedgerOperationId      string                      `json:"ledger_operation_id"`
	GrantBlockId           string                      `json:"grant_block_id"`
	CreatedAt              int64                       `json:"created_at"`
	ModifiedAt             int64                       `json:"modified_at"`
	SequenceNumber         int64                       `json:"sequence_number"`
	Object                 string                      `json:"object"`
}
type ListLedgerEntriesRequestParams struct {
	Limit          *int32                  `json:"limit,omitempty"`
	Offset         string                  `json:"offset,omitempty"`
	SubscriptionId *filter.StringFilter    `json:"subscription_id"`
	UnitId         *filter.StringFilter    `json:"unit_id"`
	CreatedAt      *filter.TimestampFilter `json:"created_at,omitempty"`
	Type           *filter.EnumFilter      `json:"type,omitempty"`
	SortBy         *filter.SortFilter      `json:"sort_by,omitempty"`
}
