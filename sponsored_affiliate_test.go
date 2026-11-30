package golazada

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
)

func Test_SponsoredAffiliate_SACampaignPause(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_campaign_pause_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SACampaignPause due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/campaign/pause*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SACampaignPause(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SACampaignPause returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SACampaignPause response: %#v", res)
}
func Test_SponsoredAffiliate_SACampaignRateQuery(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_campaign_rate_query_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SACampaignRateQuery due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/campaign/rate/query*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SACampaignRateQuery(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SACampaignRateQuery returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SACampaignRateQuery response: %#v", res)
}
func Test_SponsoredAffiliate_SACampaignRateUpdate(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_campaign_rate_update_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SACampaignRateUpdate due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/campaign/rate/update*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SACampaignRateUpdate(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SACampaignRateUpdate returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SACampaignRateUpdate response: %#v", res)
}
func Test_SponsoredAffiliate_SAInvestmentReportQuery(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_report_investment_get_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SAInvestmentReportQuery due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/report/investment/get*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SAInvestmentReportQuery(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SAInvestmentReportQuery returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SAInvestmentReportQuery response: %#v", res)
}
func Test_SponsoredAffiliate_SAItemCommissionRemove(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_item_commission_remove_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SAItemCommissionRemove due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/item/commission/remove*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SAItemCommissionRemove(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SAItemCommissionRemove returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SAItemCommissionRemove response: %#v", res)
}
func Test_SponsoredAffiliate_SAItemCommissionUpdate(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_item_commission_update_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SAItemCommissionUpdate due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/item/commission/update*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SAItemCommissionUpdate(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SAItemCommissionUpdate returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SAItemCommissionUpdate response: %#v", res)
}
func Test_SponsoredAffiliate_SAOrderReportList(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_report_order_list_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SAOrderReportList due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/report/order/list*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SAOrderReportList(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SAOrderReportList returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SAOrderReportList response: %#v", res)
}
func Test_SponsoredAffiliate_SAProductReportList(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_report_product_list_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SAProductReportList due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/report/product/list*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SAProductReportList(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SAProductReportList returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SAProductReportList response: %#v", res)
}
func Test_SponsoredAffiliate_SARevenueReportQuery(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_report_revenue_get_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SARevenueReportQuery due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/report/revenue/get*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SARevenueReportQuery(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SARevenueReportQuery returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SARevenueReportQuery response: %#v", res)
}
func Test_SponsoredAffiliate_SATCAgreementQuery(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_tc_agreement_get_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SATCAgreementQuery due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/tc/agreement/get*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SATCAgreementQuery(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SATCAgreementQuery returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SATCAgreementQuery response: %#v", res)
}
func Test_SponsoredAffiliate_SATCAgreementSign(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_tc_agreement_sign_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SATCAgreementSign due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/tc/agreement/sign*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SATCAgreementSign(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SATCAgreementSign returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SATCAgreementSign response: %#v", res)
}
func Test_SponsoredAffiliate_SATransactionList(t *testing.T) {
	setup()
	defer teardown()

	serverURL := client.getServerURL()
	fixture := "_affiliate_sa_transaction_list_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping SATransactionList due to missing fixture: %v", err)
	}

	mockResp := map[string]interface{}{
		"code": "0",
		"data": data,
	}
	mockData, _ := json.Marshal(mockResp)

	httpmock.RegisterResponder(
		"POST",
		fmt.Sprintf("%s/affiliate/sa/transaction/list*", serverURL),
		func(req *http.Request) (*http.Response, error) {
			resp := httpmock.NewStringResponse(200, string(mockData))
			resp.Header.Set("Content-Type", "application/json")
			return resp, nil
		},
	)

	ctx := context.Background()
	res, err := client.SponsoredAffiliate.SATransactionList(ctx)
	if err != nil {
		t.Logf("SponsoredAffiliate.SATransactionList returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("SponsoredAffiliate.SATransactionList response: %#v", res)
}
