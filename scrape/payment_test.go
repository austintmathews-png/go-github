// Copyright 2013 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scrape

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func Test_OrgPaymentInformation(t *testing.T) {
	t.Parallel()
	client, mux := setup(t)

	mux.HandleFunc("/organizations/o/settings/billing/payment_information", func(w http.ResponseWriter, _ *http.Request) {
		copyTestFile(t, w, "payment-information.html")
	})

	got, err := client.OrgPaymentInformation("o")
	if err != nil {
		t.Fatalf("OrgPaymentInformation returned err: %v", err)
	}

	want := PaymentInformation{
		PaymentMethod:    "Visa ending in 1234",
		LastPayment:      "$100.00 on January 1, 2024",
		Coupon:           "DISCOUNT50",
		ExtraInformation: "Company: Example Corp",
	}

	if !cmp.Equal(got, want) {
		t.Errorf("OrgPaymentInformation returned %+v, want %+v", got, want)
	}
}

func Test_OrgPaymentInformation_Error(t *testing.T) {
	t.Parallel()
	client, mux := setup(t)

	mux.HandleFunc("/organizations/o/settings/billing/payment_information", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	_, err := client.OrgPaymentInformation("o")
	if err == nil {
		t.Error("OrgPaymentInformation expected error for 404 response")
	}
}
