package sendcloud_test

import (
	"encoding/json"
	"testing"

	"github.com/afosto/sendcloud-go"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestGetPayload(t *testing.T) {
	tests := []struct {
		Name   string
		Params sendcloud.ParcelParams
	}{
		{
			Name:   "Should ignore empty weight",
			Params: sendcloud.ParcelParams{},
		},
		{
			Name: "Should include weight in request",
			Params: sendcloud.ParcelParams{
				Weight: decimal.RequireFromString("0.040"),
			},
		},
	}
	for _, test := range tests {
		payload := test.Params.GetPayload()
		b, _ := json.Marshal(payload)
		var obj map[string]map[string]interface{}

		err := json.Unmarshal(b, &obj)
		assert.NoError(t, err)

		if test.Params.Weight.IsZero() {
			_, ok := obj["parcel"]["weight"]
			assert.False(t, ok)
		}
	}
}

func TestGetPayloadTaxNumbers(t *testing.T) {
	plain := sendcloud.ParcelParams{CustomsInvoiceNr: "INV-1"}
	without, err := json.Marshal(plain.GetPayload())
	assert.NoError(t, err)
	assert.NotContains(t, string(without), "customs_information")

	params := sendcloud.ParcelParams{
		CustomsInvoiceNr:    "INV-1",
		CustomsShipmentType: int64(sendcloud.CustomsShipmentTypeCommercialGoods),
		TaxNumbers: sendcloud.ParcelTaxNumbers{
			Sender: []sendcloud.TaxNumber{{Name: "VOEC", CountryCode: "NO", Value: "2012345"}},
		},
	}
	b, err := json.Marshal(params.GetPayload())
	assert.NoError(t, err)

	var obj struct {
		Parcel struct {
			CustomsInformation json.RawMessage `json:"customs_information"`
		} `json:"parcel"`
	}
	assert.NoError(t, json.Unmarshal(b, &obj))
	assert.JSONEq(t, `{
		"customs_invoice_nr": "INV-1",
		"customs_shipment_type": 2,
		"tax_numbers": {
			"sender": [{"name": "VOEC", "country_code": "NO", "value": "2012345"}],
			"receiver": [],
			"importer_of_record": []
		}
	}`, string(obj.Parcel.CustomsInformation))
}

func TestGetResponse(t *testing.T) {
	tests := []struct {
		Name     string
		Response sendcloud.ParcelResponseContainer
		Out      sendcloud.Parcel
	}{
		{
			Name: "Should ignore nil weight",
			Response: sendcloud.ParcelResponseContainer{
				Parcel: sendcloud.ParcelResponse{},
			},
			Out: sendcloud.Parcel{},
		},
		{
			Name: "Should include weight",
			Response: sendcloud.ParcelResponseContainer{
				Parcel: sendcloud.ParcelResponse{
					Weight: "0.05",
				},
			},
			Out: sendcloud.Parcel{
				Weight: "0.05",
			},
		},
	}
	for _, test := range tests {
		res := test.Response.GetResponse()
		if test.Response.Parcel.Weight != "" {
			assert.Equal(t, test.Out.Weight, res.(*sendcloud.Parcel).Weight, test.Name)
		} else {
			assert.Equal(t, res.(*sendcloud.Parcel).Weight, "", test.Name)
		}
	}
}
