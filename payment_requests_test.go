package payos

import (
	"encoding/json"
	"testing"
)

func TestPaymentRequests(t *testing.T) {
	// TODO: implement test
	t.Skip("Test implementation pending")
}

func TestCreatePaymentLink(t *testing.T) {
	// TODO: implement test
	t.Skip("Test implementation pending")
}

func TestGetPaymentLinkInformation(t *testing.T) {
	// TODO: implement test
	t.Skip("Test implementation pending")
}

func TestCancelPaymentLink(t *testing.T) {
	// TODO: implement test
	t.Skip("Test implementation pending")
}

func TestPaymentLinkItemOptionalFieldsJSON(t *testing.T) {
	itemCode := "SP-001"
	tax := TaxPercentageEight
	tests := []struct {
		name string
		item PaymentLinkItem
		want string
	}{
		{"set", PaymentLinkItem{Name: "a", Quantity: 1, Price: 1000, TaxPercentage: &tax, ItemCode: &itemCode}, `{"name":"a","quantity":1,"price":1000,"taxPercentage":8,"itemCode":"SP-001"}`},
		{"omitted when unset", PaymentLinkItem{Name: "a", Quantity: 1, Price: 1000}, `{"name":"a","quantity":1,"price":1000}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.item)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
