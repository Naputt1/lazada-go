package golazada

import (
	"context"
)

type SponsoredAffiliateService interface {
	// SACampaignPause Pause the seller's Sponsored Affiliate campaign. Set remove_item=true to also asynchronously remove all item-level extra commissions under the campaign. A successful response does not indicate completion of asynchronous item removal.
	//
	// Path: /affiliate/sa/campaign/pause
	SACampaignPause(ctx context.Context) (*SACampaignPauseResponse, error)
	// SACampaignRateQuery Query the seller's Sponsored Affiliate campaign status, validity period, current and configured commission rates, and per-category commission thresholds. Returns an empty campaign object if no campaign exists.
	// Path: /affiliate/sa/campaign/rate/query
	SACampaignRateQuery(ctx context.Context) (*SACampaignRateQueryResponse, error)
	// SACampaignRateUpdate Create, open, or update the seller's Sponsored Affiliate campaign. Applies the supplied category commission rates and validity period. Creates a campaign if none exists, and opens the existing campaign otherwise. Categories not included in the request retain their existing rates. Returns the campaign ID. Requires the Sponsored Affiliate TC agreement to be signed first.
	// Path: /affiliate/sa/campaign/rate/update
	SACampaignRateUpdate(ctx context.Context) (*SACampaignRateUpdateResponse, error)
	// SAInvestmentReportQuery Query Sponsored Affiliate investment metrics over a date range, including promotion spend, return on investment, and spend-driven revenue, orders, and buyers. Supports daily metrics and a comparison period.
	// Path: /affiliate/sa/report/investment/get
	SAInvestmentReportQuery(ctx context.Context) (*SAInvestmentReportQueryResponse, error)
	// SAItemCommissionRemove Batch remove item-level extra commissions from Sponsored Affiliate, up to 10 items per request. Returns per-item success and failure lists.
	// Path: /affiliate/sa/item/commission/remove
	SAItemCommissionRemove(ctx context.Context) (*SAItemCommissionRemoveResponse, error)
	// SAItemCommissionUpdate Batch create or update item-level extra commissions for Sponsored Affiliate, up to 10 items per request. New items are enrolled automatically, and enrolled items are updated with the supplied commission rates. Returns per-item success and failure lists.
	// Path: /affiliate/sa/item/commission/update
	SAItemCommissionUpdate(ctx context.Context) (*SAItemCommissionUpdateResponse, error)
	// SAOrderReportList Query Sponsored Affiliate order details over a date range, including parent and sub-order numbers, fulfillment time, order and settlement statuses, and product, SKU, and category information. Supports pagination, filters, and sorting.
	// Path: /affiliate/sa/report/order/list
	SAOrderReportList(ctx context.Context) (*SAOrderReportListResponse, error)
	// SAProductReportList Query Sponsored Affiliate product performance over a date range, including promotion spend, revenue, orders, units sold, and return on investment. Supports pagination, product and category filters, and sorting.
	// Path: /affiliate/sa/report/product/list
	SAProductReportList(ctx context.Context) (*SAProductReportListResponse, error)
	// SARevenueReportQuery Query Sponsored Affiliate revenue metrics over a date range, including promoted revenue, orders, units sold, pageviews, and buyers. Supports daily metrics and a comparison period.
	// Path: /affiliate/sa/report/revenue/get
	SARevenueReportQuery(ctx context.Context) (*SARevenueReportQueryResponse, error)
	// SATCAgreementQuery Query the latest Sponsored Affiliate terms & conditions agreement URL and whether the seller has signed it.
	// Path: /affiliate/sa/tc/agreement/get
	SATCAgreementQuery(ctx context.Context) (*SATCAgreementQueryResponse, error)
	// SATCAgreementSign Sign the latest Sponsored Affiliate terms & conditions agreement on behalf of the seller, and return whether the seller is signed.
	// Path: /affiliate/sa/tc/agreement/sign
	SATCAgreementSign(ctx context.Context) (*SATCAgreementSignResponse, error)
	// SATransactionList Query Sponsored Affiliate wallet transactions over a date range, including transaction amounts, tax amounts, total amounts including tax, categories, top-up methods, and statuses. Supports pagination and filtering by transaction type, transaction status, and wallet type.
	// Path: /affiliate/sa/transaction/list
	SATransactionList(ctx context.Context) (*SATransactionListResponse, error)
}

type SponsoredAffiliateServiceOp[T any] struct {
	client *Client[T]
}

// SACampaignPause Pause the seller's Sponsored Affiliate campaign. Set remove_item=true to also asynchronously remove all item-level extra commissions under the campaign. A successful response does not indicate completion of asynchronous item removal.
//
// Path: /affiliate/sa/campaign/pause
func (s *SponsoredAffiliateServiceOp[T]) SACampaignPause(ctx context.Context) (*SACampaignPauseResponse, error) {
	path := "/affiliate/sa/campaign/pause"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SACampaignPauseResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SACampaignRateQuery Query the seller's Sponsored Affiliate campaign status, validity period, current and configured commission rates, and per-category commission thresholds. Returns an empty campaign object if no campaign exists.
// Path: /affiliate/sa/campaign/rate/query
func (s *SponsoredAffiliateServiceOp[T]) SACampaignRateQuery(ctx context.Context) (*SACampaignRateQueryResponse, error) {
	path := "/affiliate/sa/campaign/rate/query"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SACampaignRateQueryResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SACampaignRateUpdate Create, open, or update the seller's Sponsored Affiliate campaign. Applies the supplied category commission rates and validity period. Creates a campaign if none exists, and opens the existing campaign otherwise. Categories not included in the request retain their existing rates. Returns the campaign ID. Requires the Sponsored Affiliate TC agreement to be signed first.
// Path: /affiliate/sa/campaign/rate/update
func (s *SponsoredAffiliateServiceOp[T]) SACampaignRateUpdate(ctx context.Context) (*SACampaignRateUpdateResponse, error) {
	path := "/affiliate/sa/campaign/rate/update"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SACampaignRateUpdateResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SAInvestmentReportQuery Query Sponsored Affiliate investment metrics over a date range, including promotion spend, return on investment, and spend-driven revenue, orders, and buyers. Supports daily metrics and a comparison period.
// Path: /affiliate/sa/report/investment/get
func (s *SponsoredAffiliateServiceOp[T]) SAInvestmentReportQuery(ctx context.Context) (*SAInvestmentReportQueryResponse, error) {
	path := "/affiliate/sa/report/investment/get"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SAInvestmentReportQueryResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SAItemCommissionRemove Batch remove item-level extra commissions from Sponsored Affiliate, up to 10 items per request. Returns per-item success and failure lists.
// Path: /affiliate/sa/item/commission/remove
func (s *SponsoredAffiliateServiceOp[T]) SAItemCommissionRemove(ctx context.Context) (*SAItemCommissionRemoveResponse, error) {
	path := "/affiliate/sa/item/commission/remove"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SAItemCommissionRemoveResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SAItemCommissionUpdate Batch create or update item-level extra commissions for Sponsored Affiliate, up to 10 items per request. New items are enrolled automatically, and enrolled items are updated with the supplied commission rates. Returns per-item success and failure lists.
// Path: /affiliate/sa/item/commission/update
func (s *SponsoredAffiliateServiceOp[T]) SAItemCommissionUpdate(ctx context.Context) (*SAItemCommissionUpdateResponse, error) {
	path := "/affiliate/sa/item/commission/update"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SAItemCommissionUpdateResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SAOrderReportList Query Sponsored Affiliate order details over a date range, including parent and sub-order numbers, fulfillment time, order and settlement statuses, and product, SKU, and category information. Supports pagination, filters, and sorting.
// Path: /affiliate/sa/report/order/list
func (s *SponsoredAffiliateServiceOp[T]) SAOrderReportList(ctx context.Context) (*SAOrderReportListResponse, error) {
	path := "/affiliate/sa/report/order/list"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SAOrderReportListResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SAProductReportList Query Sponsored Affiliate product performance over a date range, including promotion spend, revenue, orders, units sold, and return on investment. Supports pagination, product and category filters, and sorting.
// Path: /affiliate/sa/report/product/list
func (s *SponsoredAffiliateServiceOp[T]) SAProductReportList(ctx context.Context) (*SAProductReportListResponse, error) {
	path := "/affiliate/sa/report/product/list"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SAProductReportListResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SARevenueReportQuery Query Sponsored Affiliate revenue metrics over a date range, including promoted revenue, orders, units sold, pageviews, and buyers. Supports daily metrics and a comparison period.
// Path: /affiliate/sa/report/revenue/get
func (s *SponsoredAffiliateServiceOp[T]) SARevenueReportQuery(ctx context.Context) (*SARevenueReportQueryResponse, error) {
	path := "/affiliate/sa/report/revenue/get"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SARevenueReportQueryResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SATCAgreementQuery Query the latest Sponsored Affiliate terms & conditions agreement URL and whether the seller has signed it.
// Path: /affiliate/sa/tc/agreement/get
func (s *SponsoredAffiliateServiceOp[T]) SATCAgreementQuery(ctx context.Context) (*SATCAgreementQueryResponse, error) {
	path := "/affiliate/sa/tc/agreement/get"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SATCAgreementQueryResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SATCAgreementSign Sign the latest Sponsored Affiliate terms & conditions agreement on behalf of the seller, and return whether the seller is signed.
// Path: /affiliate/sa/tc/agreement/sign
func (s *SponsoredAffiliateServiceOp[T]) SATCAgreementSign(ctx context.Context) (*SATCAgreementSignResponse, error) {
	path := "/affiliate/sa/tc/agreement/sign"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SATCAgreementSignResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}

// SATransactionList Query Sponsored Affiliate wallet transactions over a date range, including transaction amounts, tax amounts, total amounts including tax, categories, top-up methods, and statuses. Supports pagination and filtering by transaction type, transaction status, and wallet type.
// Path: /affiliate/sa/transaction/list
func (s *SponsoredAffiliateServiceOp[T]) SATransactionList(ctx context.Context) (*SATransactionListResponse, error) {
	path := "/affiliate/sa/transaction/list"
	var params map[string]string
	wrapper, err := s.client.Post(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	resp := new(SATransactionListResponse)
	resp.Code = wrapper.Code
	resp.Type = wrapper.Type
	resp.Message = wrapper.Message
	resp.RequestID = wrapper.RequestID
	return resp, nil
}
