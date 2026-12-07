package golazada

type CategoryThreshold struct {
	CategoryName          string `json:"category_name"`           // [Required]
	CategoryId            int64  `json:"category_id"`             // [Required]
	CurrentCommissionRate string `json:"current_commission_rate"` // [Required]
	MinCommissionRate     string `json:"min_commission_rate"`     // [Required]
	MaxCommissionRate     string `json:"max_commission_rate"`     // [Required]
	SettingCommissionRate string `json:"setting_commission_rate"` // [Required]
}
type Comparison struct {
	Date                 string              `json:"date"`                   // [Required]
	SpendDrivenRevenue   *SpendDrivenRevenue `json:"spend_driven_revenue"`   // [Required]
	TotalPromotedBuyers  string              `json:"total_promoted_buyers"`  // [Required]
	SpendDrivenBuyers    string              `json:"spend_driven_buyers"`    // [Required]
	CostPerBuyer         *SpendDrivenRevenue `json:"cost_per_buyer"`         // [Required]
	CostPerOrder         *SpendDrivenRevenue `json:"cost_per_order"`         // [Required]
	TotalPromotedRevenue *SpendDrivenRevenue `json:"total_promoted_revenue"` // [Required]
	Spend                *SpendDrivenRevenue `json:"spend"`                  // [Required]
	TotalPromotedOrders  string              `json:"total_promoted_orders"`  // [Required]
	SpendDrivenOrders    string              `json:"spend_driven_orders"`    // [Required]
	Roi                  string              `json:"roi"`                    // [Required]
}
type Detail struct {
	TaxAmount FlexString `json:"tax_amount"` // [Required]
}
type FailedItems struct {
	ErrorMsg  string `json:"error_msg"`  // [Required]
	ItemId    int64  `json:"item_id"`    // [Required]
	ErrorCode string `json:"error_code"` // [Required]
}
type ResponseDataResultResult struct {
	Date                 string              `json:"date"`                   // [Required]
	EndDate              string              `json:"end_date"`               // [Required]
	Comparison           *Comparison         `json:"comparison"`             // [Required]
	SpendDrivenBuyers    string              `json:"spend_driven_buyers"`    // [Required]
	CostPerOrder         *SpendDrivenRevenue `json:"cost_per_order"`         // [Required]
	TotalPromotedRevenue *SpendDrivenRevenue `json:"total_promoted_revenue"` // [Required]
	TotalPromotedOrders  string              `json:"total_promoted_orders"`  // [Required]
	CompareEndDate       string              `json:"compare_end_date"`       // [Required]
	SpendDrivenOrders    string              `json:"spend_driven_orders"`    // [Required]
	Roi                  string              `json:"roi"`                    // [Required]
	ComparisonDaily      []Comparison        `json:"comparison_daily"`       // [Required]
	SpendDrivenRevenue   *SpendDrivenRevenue `json:"spend_driven_revenue"`   // [Required]
	TotalPromotedBuyers  string              `json:"total_promoted_buyers"`  // [Required]
	CompareStartDate     string              `json:"compare_start_date"`     // [Required]
	CostPerBuyer         *SpendDrivenRevenue `json:"cost_per_buyer"`         // [Required]
	Spend                *SpendDrivenRevenue `json:"spend"`                  // [Required]
	Daily                []Comparison        `json:"daily"`                  // [Required]
	StartDate            string              `json:"start_date"`             // [Required]
}
type ResponseDataResultResultList struct {
	TaxAmount       FlexString          `json:"tax_amount"`       // [Required]
	TransactionId   string              `json:"transaction_id"`   // [Required]
	Amount          *SpendDrivenRevenue `json:"amount"`           // [Required]
	TopUpMethods    string              `json:"top_up_methods"`   // [Required]
	Wallet          string              `json:"wallet"`           // [Required]
	DateTime        string              `json:"date_time"`        // [Required]
	TotalAmount     *SpendDrivenRevenue `json:"total_amount"`     // [Required]
	SubCategory     string              `json:"sub_category"`     // [Required]
	Detail          *Detail             `json:"detail"`           // [Required]
	TransactionType string              `json:"transaction_type"` // [Required]
	Category        string              `json:"category"`         // [Required]
	Status          string              `json:"status"`           // [Required]
}
type ResultComparison struct {
	Date                   string              `json:"date"`                      // [Required]
	NewBuyers              string              `json:"new_buyers"`                // [Required]
	Pageviews              string              `json:"pageviews"`                 // [Required]
	Buyers                 string              `json:"buyers"`                    // [Required]
	TotalPromotedRevenue   *SpendDrivenRevenue `json:"total_promoted_revenue"`    // [Required]
	UniqueVisitors         string              `json:"unique_visitors"`           // [Required]
	TotalPromotedOrders    string              `json:"total_promoted_orders"`     // [Required]
	AverageOrderValue      *SpendDrivenRevenue `json:"average_order_value"`       // [Required]
	RevenuePerBuyer        *SpendDrivenRevenue `json:"revenue_per_buyer"`         // [Required]
	TotalPromotedUnitsSold string              `json:"total_promoted_units_sold"` // [Required]
}
type ResultList struct {
	OrderStatus      string `json:"order_status"`      // [Required]
	SettlementStatus string `json:"settlement_status"` // [Required]
	CategoryName     string `json:"category_name"`     // [Required]
	FulfilledTime    string `json:"fulfilled_time"`    // [Required]
	OrderNumber      string `json:"order_number"`      // [Required]
	ProductId        int64  `json:"product_id"`        // [Required]
	SkuId            int64  `json:"sku_id"`            // [Required]
	SubOrderId       string `json:"sub_order_id"`      // [Required]
	ProductName      string `json:"product_name"`      // [Required]
}
type ResultResult struct {
	SettingStatus            string              `json:"setting_status"`              // [Required]
	EndDate                  string              `json:"end_date"`                    // [Required]
	CategoryThresholdList    []CategoryThreshold `json:"category_threshold_list"`     // [Required]
	MinCommissionRate        string              `json:"min_commission_rate"`         // [Required]
	CurrentStatus            string              `json:"current_status"`              // [Required]
	CurrentAllCommissionRate string              `json:"current_all_commission_rate"` // [Required]
	MaxCommissionRate        string              `json:"max_commission_rate"`         // [Required]
	SettingAllCommissionRate string              `json:"setting_all_commission_rate"` // [Required]
	LongTerm                 string              `json:"long_term"`                   // [Required]
	CampaignId               string              `json:"campaign_id"`                 // [Required]
	Open                     string              `json:"open"`                        // [Required]
	StartDate                string              `json:"start_date"`                  // [Required]
}
type ResultResultList struct {
	UnitsSold   string              `json:"units_sold"`   // [Required]
	Revenue     *SpendDrivenRevenue `json:"revenue"`      // [Required]
	ItemId      int64               `json:"item_id"`      // [Required]
	Spend       *SpendDrivenRevenue `json:"spend"`        // [Required]
	Orders      string              `json:"orders"`       // [Required]
	Roi         string              `json:"roi"`          // [Required]
	ProductName string              `json:"product_name"` // [Required]
}
type SACampaignPauseResponse struct {
	BaseResponse                                    // Common response fields
	Result       *SACampaignPauseResponseDataResult `json:"result,omitempty"` //
}
type SACampaignPauseResponseDataResult struct {
	Paused    string `json:"paused"`     // [Required]
	ErrorMsg  string `json:"error_msg"`  // [Required]
	Success   bool   `json:"success"`    // [Required]
	ErrorCode string `json:"error_code"` // [Required]
}
type SACampaignRateQueryResponse struct {
	BaseResponse                                        // Common response fields
	Result       *SACampaignRateQueryResponseDataResult `json:"result,omitempty"` //
}
type SACampaignRateQueryResponseDataResult struct {
	Result    *ResultResult `json:"result"`     // [Required]
	ErrorMsg  string        `json:"error_msg"`  // [Required]
	Success   bool          `json:"success"`    // [Required]
	ErrorCode string        `json:"error_code"` // [Required]
}
type SACampaignRateUpdateResponse struct {
	BaseResponse                                         // Common response fields
	Result       *SACampaignRateUpdateResponseDataResult `json:"result,omitempty"` //
}
type SACampaignRateUpdateResponseDataResult struct {
	ErrorMsg   string `json:"error_msg"`   // [Required]
	Success    bool   `json:"success"`     // [Required]
	ErrorCode  string `json:"error_code"`  // [Required]
	CampaignId string `json:"campaign_id"` // [Required]
}
type SAInvestmentReportQueryResponse struct {
	BaseResponse                                            // Common response fields
	Result       *SAInvestmentReportQueryResponseDataResult `json:"result,omitempty"` //
}
type SAInvestmentReportQueryResponseDataResult struct {
	Result    *ResponseDataResultResult `json:"result"`     // [Required]
	ErrorMsg  string                    `json:"error_msg"`  // [Required]
	Success   bool                      `json:"success"`    // [Required]
	ErrorCode string                    `json:"error_code"` // [Required]
}
type SAItemCommissionRemoveResponse struct {
	BaseResponse                                           // Common response fields
	Result       *SAItemCommissionRemoveResponseDataResult `json:"result,omitempty"` //
}
type SAItemCommissionRemoveResponseDataResult struct {
	Result    *SAItemCommissionRemoveResponseDataResultResult `json:"result"`     // [Required]
	ErrorMsg  string                                          `json:"error_msg"`  // [Required]
	Success   bool                                            `json:"success"`    // [Required]
	ErrorCode string                                          `json:"error_code"` // [Required]
}
type SAItemCommissionRemoveResponseDataResultResult struct {
	SuccessItemIds []string      `json:"success_item_ids"` // [Required]
	FailedItems    []FailedItems `json:"failed_items"`     // [Required]
}
type SAItemCommissionUpdateResponse struct {
	BaseResponse                                           // Common response fields
	Result       *SAItemCommissionRemoveResponseDataResult `json:"result,omitempty"` //
}
type SAOrderReportListResponse struct {
	BaseResponse                                      // Common response fields
	Result       *SAOrderReportListResponseDataResult `json:"result,omitempty"` //
}
type SAOrderReportListResponseDataResult struct {
	Result    *SAOrderReportListResponseDataResultResult `json:"result"`     // [Required]
	ErrorMsg  string                                     `json:"error_msg"`  // [Required]
	Success   bool                                       `json:"success"`    // [Required]
	ErrorCode string                                     `json:"error_code"` // [Required]
}
type SAOrderReportListResponseDataResultResult struct {
	Total    int64        `json:"total"`     // [Required]
	PageNo   string       `json:"page_no"`   // [Required]
	List     []ResultList `json:"list"`      // [Required]
	PageSize int64        `json:"page_size"` // [Required]
}
type SAProductReportListResponse struct {
	BaseResponse                                        // Common response fields
	Result       *SAProductReportListResponseDataResult `json:"result,omitempty"` //
}
type SAProductReportListResponseDataResult struct {
	Result    *SAProductReportListResponseDataResultResult `json:"result"`     // [Required]
	ErrorMsg  string                                       `json:"error_msg"`  // [Required]
	Success   bool                                         `json:"success"`    // [Required]
	ErrorCode string                                       `json:"error_code"` // [Required]
}
type SAProductReportListResponseDataResultResult struct {
	Total    int64              `json:"total"`     // [Required]
	PageNo   string             `json:"page_no"`   // [Required]
	List     []ResultResultList `json:"list"`      // [Required]
	PageSize int64              `json:"page_size"` // [Required]
}
type SARevenueReportQueryResponse struct {
	BaseResponse                                         // Common response fields
	Result       *SARevenueReportQueryResponseDataResult `json:"result,omitempty"` //
}
type SARevenueReportQueryResponseDataResult struct {
	Result    *SARevenueReportQueryResponseDataResultResult `json:"result"`     // [Required]
	ErrorMsg  string                                        `json:"error_msg"`  // [Required]
	Success   bool                                          `json:"success"`    // [Required]
	ErrorCode string                                        `json:"error_code"` // [Required]
}
type SARevenueReportQueryResponseDataResultResult struct {
	Date                   string              `json:"date"`                      // [Required]
	EndDate                string              `json:"end_date"`                  // [Required]
	Comparison             *ResultComparison   `json:"comparison"`                // [Required]
	Buyers                 string              `json:"buyers"`                    // [Required]
	TotalPromotedRevenue   *SpendDrivenRevenue `json:"total_promoted_revenue"`    // [Required]
	UniqueVisitors         string              `json:"unique_visitors"`           // [Required]
	TotalPromotedOrders    string              `json:"total_promoted_orders"`     // [Required]
	CompareEndDate         string              `json:"compare_end_date"`          // [Required]
	ComparisonDaily        []ResultComparison  `json:"comparison_daily"`          // [Required]
	NewBuyers              string              `json:"new_buyers"`                // [Required]
	Pageviews              string              `json:"pageviews"`                 // [Required]
	CompareStartDate       string              `json:"compare_start_date"`        // [Required]
	Daily                  []ResultComparison  `json:"daily"`                     // [Required]
	AverageOrderValue      *SpendDrivenRevenue `json:"average_order_value"`       // [Required]
	RevenuePerBuyer        *SpendDrivenRevenue `json:"revenue_per_buyer"`         // [Required]
	TotalPromotedUnitsSold string              `json:"total_promoted_units_sold"` // [Required]
	StartDate              string              `json:"start_date"`                // [Required]
}
type SATCAgreementQueryResponse struct {
	BaseResponse                                       // Common response fields
	Result       *SATCAgreementQueryResponseDataResult `json:"result,omitempty"` //
}
type SATCAgreementQueryResponseDataResult struct {
	Result    *SATCAgreementQueryResponseDataResultResult `json:"result"`     // [Required]
	ErrorMsg  string                                      `json:"error_msg"`  // [Required]
	Success   bool                                        `json:"success"`    // [Required]
	ErrorCode string                                      `json:"error_code"` // [Required]
}
type SATCAgreementQueryResponseDataResultResult struct {
	Signed string `json:"signed"` // [Required]
	TcUrl  string `json:"tc_url"` // [Required]
}
type SATCAgreementSignResponse struct {
	BaseResponse                                      // Common response fields
	Result       *SATCAgreementSignResponseDataResult `json:"result,omitempty"` //
}
type SATCAgreementSignResponseDataResult struct {
	Result    *SATCAgreementSignResponseDataResultResult `json:"result"`     // [Required]
	ErrorMsg  string                                     `json:"error_msg"`  // [Required]
	Success   bool                                       `json:"success"`    // [Required]
	ErrorCode string                                     `json:"error_code"` // [Required]
}
type SATCAgreementSignResponseDataResultResult struct {
	Signed string `json:"signed"` // [Required]
}
type SATransactionListResponse struct {
	BaseResponse                                      // Common response fields
	Result       *SATransactionListResponseDataResult `json:"result,omitempty"` //
}
type SATransactionListResponseDataResult struct {
	Result    *SATransactionListResponseDataResultResult `json:"result"`     // [Required]
	ErrorMsg  string                                     `json:"error_msg"`  // [Required]
	Success   bool                                       `json:"success"`    // [Required]
	ErrorCode string                                     `json:"error_code"` // [Required]
}
type SATransactionListResponseDataResultResult struct {
	Total    int64                          `json:"total"`     // [Required]
	PageNo   string                         `json:"page_no"`   // [Required]
	List     []ResponseDataResultResultList `json:"list"`      // [Required]
	PageSize int64                          `json:"page_size"` // [Required]
}
type SpendDrivenRevenue struct {
	Currency string `json:"currency"` // [Required]
	Value    string `json:"value"`    // [Required]
}
