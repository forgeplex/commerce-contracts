package commercecontracts_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/forgeplex/appkit/contract"
	"github.com/forgeplex/commerce-contracts/go/catalogv1"
	"github.com/forgeplex/commerce-contracts/go/directoryv2"
	"github.com/forgeplex/commerce-contracts/go/groupsv2"
	"github.com/forgeplex/commerce-contracts/go/sourcesv2"
)

// The fixture deliberately returns values derived from each input. A lost
// field or mismatched wire name must fail the client round trip.
type commerceService struct{}

func (commerceService) GetListing(_ context.Context, req catalogv1.GetListingRequest) (catalogv1.GetListingReply, error) {
	return catalogv1.GetListingReply{Product: catalogv1.ListingProduct{ProductID: req.ProductID}, Prices: []catalogv1.ListingPrice{{Currency: "BRL", Amount: "12.3400"}}}, nil
}
func (commerceService) BootstrapDirectory(_ context.Context, req directoryv2.BootstrapDirectoryRequestV2) (directoryv2.BootstrapDirectoryResponseV2, error) {
	return directoryv2.BootstrapDirectoryResponseV2{Configured: len(req.Merchants) == 1 && len(req.Bindings) == 1 && req.Bindings[0].MerchantID == "merchant" && req.Merchants[0].MerchantID == req.Bindings[0].MerchantID}, nil
}
func (commerceService) LoginMerchants(_ context.Context, req directoryv2.LoginMerchantsRequestV2) (directoryv2.LoginMerchantsResponseV2, error) {
	return directoryv2.LoginMerchantsResponseV2{Merchants: []directoryv2.MerchantV2{{Name: req.Subject}}}, nil
}
func (commerceService) CheckMembership(_ context.Context, req directoryv2.CheckMembershipRequestV2) (directoryv2.CheckMembershipResponseV2, error) {
	return directoryv2.CheckMembershipResponseV2{Allowed: req.MerchantID == "merchant" && req.Subject == "alice" && req.Role == "merchant", Permissions: []string{"orders.read"}}, nil
}
func (commerceService) CheckProductGroup(_ context.Context, req groupsv2.CheckProductGroupRequestV2) (groupsv2.CheckProductGroupResponseV2, error) {
	return groupsv2.CheckProductGroupResponseV2{Exists: req.GroupID == "group"}, nil
}
func (commerceService) ActiveSources(_ context.Context, req sourcesv2.ActiveSourcesRequestV2) (sourcesv2.ActiveSourcesResponseV2, error) {
	return sourcesv2.ActiveSourcesResponseV2{Sources: []sourcesv2.SignalV2{{ID: req.SourceID, Kind: "order"}}}, nil
}

// This checks HTTP serialization and synthetic credential transport only.
// The test server does not implement production identity verification.
func TestCommerceContractsOverTLS(t *testing.T) {
	svc := commerceService{}
	mux := http.NewServeMux()
	mux.Handle("/get-listing", catalogv1.NewHTTPHandler(svc))
	mux.Handle("/v2/directory/", directoryv2.NewHTTPHandlerV2(svc))
	mux.Handle("/v2/catalog/", groupsv2.NewHTTPHandlerV2(svc))
	mux.Handle("/v2/workspace/", sourcesv2.NewHTTPHandlerV2(svc))
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(contract.HeaderServiceAuthorization) != "Bearer fixture" {
			http.Error(w, "fixture header missing", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	defer server.Close()
	opts := contract.SecureClientOptions{Audience: "commerce-test", HTTPClient: server.Client(), Credentials: contract.ServiceCredentialProviderFunc(func(context.Context, contract.ServiceScope) (contract.ServiceCredential, error) {
		return contract.ServiceCredential{Token: "fixture", ExpiresAt: time.Now().Add(time.Minute)}, nil
	})}
	t.Run("catalog", func(t *testing.T) {
		c, err := catalogv1.NewSecureClient(server.URL, opts)
		if err != nil {
			t.Fatal(err)
		}
		listing, err := c.GetListing(t.Context(), catalogv1.GetListingRequest{ProductID: "product"})
		if err != nil || listing.Product.ProductID != "product" || len(listing.Prices) != 1 || listing.Prices[0].Amount != "12.3400" {
			t.Fatalf("listing %+v: %v", listing, err)
		}
	})
	t.Run("directory", func(t *testing.T) {
		c, err := directoryv2.NewSecureClientV2(server.URL, opts, directoryv2.TimeoutsV2{})
		if err != nil {
			t.Fatal(err)
		}
		setup, err := c.BootstrapDirectory(t.Context(), directoryv2.BootstrapDirectoryRequestV2{Merchants: []directoryv2.MerchantV2{{MerchantID: "merchant"}}, Bindings: []directoryv2.BindingV2{{MerchantID: "merchant"}}})
		if err != nil || !setup.Configured {
			t.Fatalf("bootstrap %+v: %v", setup, err)
		}
		merchants, err := c.LoginMerchants(t.Context(), directoryv2.LoginMerchantsRequestV2{Subject: "alice"})
		if err != nil || len(merchants.Merchants) != 1 || merchants.Merchants[0].Name != "alice" {
			t.Fatalf("merchants %+v: %v", merchants, err)
		}
		membership, err := c.CheckMembership(t.Context(), directoryv2.CheckMembershipRequestV2{Subject: "alice", MerchantID: "merchant", Role: "merchant"})
		if err != nil || !membership.Allowed || len(membership.Permissions) != 1 || membership.Permissions[0] != "orders.read" {
			t.Fatalf("membership %+v: %v", membership, err)
		}
	})
	t.Run("groups", func(t *testing.T) {
		c, err := groupsv2.NewSecureClientV2(server.URL, opts, groupsv2.TimeoutsV2{})
		if err != nil {
			t.Fatal(err)
		}
		group, err := c.CheckProductGroup(t.Context(), groupsv2.CheckProductGroupRequestV2{GroupID: "group"})
		if err != nil || !group.Exists {
			t.Fatalf("group %+v: %v", group, err)
		}
	})
	t.Run("sources", func(t *testing.T) {
		c, err := sourcesv2.NewSecureClientV2(server.URL, opts, sourcesv2.TimeoutsV2{})
		if err != nil {
			t.Fatal(err)
		}
		sources, err := c.ActiveSources(t.Context(), sourcesv2.ActiveSourcesRequestV2{SourceID: "source"})
		if err != nil || len(sources.Sources) != 1 || sources.Sources[0].ID != "source" {
			t.Fatalf("sources %+v: %v", sources, err)
		}
	})
}

func TestCommerceContractsRejectMalformedWire(t *testing.T) {
	svc := commerceService{}
	for _, tc := range []struct {
		path    string
		handler http.Handler
		body    string
	}{
		{"/get-listing", catalogv1.NewHTTPHandler(svc), `{"product_id":"item","extra":true}`},
		{"/v2/directory/bootstrap", directoryv2.NewHTTPHandlerV2(svc), `{"merchants":[{"extra":true}]}`},
		{"/v2/directory/login", directoryv2.NewHTTPHandlerV2(svc), `{"subject":"alice","subject":"bob"}`},
		{"/v2/directory/check", directoryv2.NewHTTPHandlerV2(svc), `{"merchant_id":null}`},
		{"/v2/catalog/check-group", groupsv2.NewHTTPHandlerV2(svc), `{"group_id":123}`},
		{"/v2/workspace/sources", sourcesv2.NewHTTPHandlerV2(svc), `{"source_id":"s"}{}`},
		// Tenant identity comes from the trusted context, never from the request body.
		{"/get-listing", catalogv1.NewHTTPHandler(svc), `{"product_id":"item","tenant_id":"other"}`},
		{"/v2/directory/bootstrap", directoryv2.NewHTTPHandlerV2(svc), `{"merchants":[],"tenant_id":"other"}`},
		{"/v2/directory/login", directoryv2.NewHTTPHandlerV2(svc), `{"subject":"alice","tenant_id":"other"}`},
		{"/v2/directory/check", directoryv2.NewHTTPHandlerV2(svc), `{"merchant_id":"m","subject":"u","role":"r","tenant_id":"other"}`},
		{"/v2/catalog/check-group", groupsv2.NewHTTPHandlerV2(svc), `{"group_id":"g","tenant_id":"other"}`},
		{"/v2/workspace/sources", sourcesv2.NewHTTPHandlerV2(svc), `{"source_id":"s","tenant_id":"other"}`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			tc.handler.ServeHTTP(w, req)
			if w.Code != http.StatusUnprocessableEntity {
				t.Fatalf("expected 422, got %d", w.Code)
			}
		})
	}
}
