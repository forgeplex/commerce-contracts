package commercecontracts_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/forgeplex/commerce-contracts/go/catalogv1"
	"github.com/forgeplex/commerce-contracts/go/directoryv2"
	"github.com/forgeplex/commerce-contracts/go/groupsv2"
)

type countedService struct {
	commerceService
	calls int
}

func (s *countedService) GetListing(ctx context.Context, req catalogv1.GetListingRequest) (catalogv1.GetListingReply, error) {
	s.calls++
	return s.commerceService.GetListing(ctx, req)
}

func (s *countedService) LoginMerchants(ctx context.Context, req directoryv2.LoginMerchantsRequestV2) (directoryv2.LoginMerchantsResponseV2, error) {
	s.calls++
	return s.commerceService.LoginMerchants(ctx, req)
}

func (s *countedService) CheckMembership(ctx context.Context, req directoryv2.CheckMembershipRequestV2) (directoryv2.CheckMembershipResponseV2, error) {
	s.calls++
	return s.commerceService.CheckMembership(ctx, req)
}

func (s *countedService) CheckProductGroup(ctx context.Context, req groupsv2.CheckProductGroupRequestV2) (groupsv2.CheckProductGroupResponseV2, error) {
	s.calls++
	return s.commerceService.CheckProductGroup(ctx, req)
}

func TestRequiredRequestMembers(t *testing.T) {
	const (
		listing = "/get-listing"
		login   = "/v2/directory/login"
		check   = "/v2/directory/check"
		group   = "/v2/catalog/check-group"
	)
	for _, tc := range []struct {
		name, path, body string
		valid            bool
	}{
		{"missing product", listing, `{}`, false},
		{"missing login subject", login, `{}`, false},
		{"missing membership", check, `{}`, false},
		{"missing subject", check, `{"merchant_id":"m","role":"r"}`, false},
		{"missing merchant", check, `{"subject":"a","role":"r"}`, false},
		{"missing role", check, `{"subject":"a","merchant_id":"m"}`, false},
		{"missing group", group, `{}`, false},
		{"wrong case", login, `{"Subject":"a"}`, false},
		{"null member", check, `{"subject":"a","merchant_id":"m","role":null}`, false},
		{"unknown", group, `{"group_id":"g","extra":true}`, false},
		{"duplicate", login, `{"subject":"a","sub\u006aect":"b"}`, false},
		{"wrong type", group, `{"group_id":12}`, false},
		{"trailing document", listing, `{"product_id":"p"}{}`, false},
		// Required checks presence. These schemas do not declare minLength.
		{"empty product", listing, `{"product_id":""}`, true},
		{"empty login subject", login, `{"subject":""}`, true},
		{"empty membership", check, `{"subject":"","merchant_id":"","role":""}`, true},
		{"empty group", group, `{"group_id":""}`, true},
		{"escaped key", login, `{"sub\u006aect":"alice"}`, true},
		{"reordered membership", check, `{"role":"r","merchant_id":"m","subject":"a"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := new(countedService)
			mux := http.NewServeMux()
			mux.Handle(listing, catalogv1.NewHTTPHandler(svc))
			mux.Handle("/v2/directory/", directoryv2.NewHTTPHandlerV2(svc))
			mux.Handle(group, groupsv2.NewHTTPHandlerV2(svc))
			w := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			mux.ServeHTTP(w, req)
			status, calls := http.StatusUnprocessableEntity, 0
			if tc.valid {
				status, calls = http.StatusOK, 1
			}
			if w.Code != status || svc.calls != calls {
				t.Errorf("status=%d calls=%d, want %d and %d", w.Code, svc.calls, status, calls)
			}
		})
	}
}
