// Copyright 2013 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scrape

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestOrgPaymentInformation(t *testing.T) {
	t.Parallel()
	client, mux := setup(t)

	mux.HandleFunc("/organizations/testorg/settings/billing/payment_information", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<html>
			<main>
				<h4 class="mb-1">Payment method</h4>
				<p>Visa ending in 1234</p>
				<h4 class="mb-1">Last payment</h4>
				<p>$100.00 on January 1, 2024</p>
				<h4 class="mb-1">Coupon</h4>
				<p>DISCOUNT50</p>
				<h4 class="mb-1">Extra information</h4>
				<p>Some extra info here</p>
			</main>
		</html>`)
	})

	got, err := client.OrgPaymentInformation("testorg")
	if err != nil {
		t.Fatalf("OrgPaymentInformation returned error: %v", err)
	}

	want := PaymentInformation{
		PaymentMethod:    "Visa ending in 1234",
		LastPayment:      "$100.00 on January 1, 2024",
		Coupon:           "DISCOUNT50",
		ExtraInformation: "Some extra info here",
	}

	if !cmp.Equal(got, want) {
		t.Errorf("OrgPaymentInformation returned %+v, want %+v", got, want)
	}
}

func TestOrgPaymentInformation_PartialData(t *testing.T) {
	t.Parallel()
	client, mux := setup(t)

	mux.HandleFunc("/organizations/testorg/settings/billing/payment_information", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<html>
			<main>
				<h4 class="mb-1">Payment method</h4>
				<p>Credit Card</p>
			</main>
		</html>`)
	})

	got, err := client.OrgPaymentInformation("testorg")
	if err != nil {
		t.Fatalf("OrgPaymentInformation returned error: %v", err)
	}

	want := PaymentInformation{
		PaymentMethod: "Credit Card",
	}

	if !cmp.Equal(got, want) {
		t.Errorf("OrgPaymentInformation returned %+v, want %+v", got, want)
	}
}

func TestOrgPaymentInformation_NoData(t *testing.T) {
	t.Parallel()
	client, mux := setup(t)

	mux.HandleFunc("/organizations/testorg/settings/billing/payment_information", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<html><main></main></html>`)
	})

	got, err := client.OrgPaymentInformation("testorg")
	if err != nil {
		t.Fatalf("OrgPaymentInformation returned error: %v", err)
	}

	want := PaymentInformation{}

	if !cmp.Equal(got, want) {
		t.Errorf("OrgPaymentInformation returned %+v, want %+v", got, want)
	}
}

func TestOrgPaymentInformation_Error(t *testing.T) {
	t.Parallel()
	client, mux := setup(t)

	mux.HandleFunc("/organizations/testorg/settings/billing/payment_information", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	_, err := client.OrgPaymentInformation("testorg")
	if err == nil {
		t.Error("OrgPaymentInformation should return error for 404 response")
	}
}
