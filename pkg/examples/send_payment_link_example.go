package main

import (
	"fmt"
	"log"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func sendPaymentLinkExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.PaymentLinkRequest{
		TransactionRef: "<TX REF>",
		Amount:         "199.99",
		Description:    "Widget",
		Subject:        "Widget invoice",
		Transaction: &blockchyp.TransactionDisplayTransaction{
			Subtotal: "195.00",
			Tax:      "4.99",
			Total:    "199.99",
			Items: []*blockchyp.TransactionDisplayItem{
				&blockchyp.TransactionDisplayItem{
					Description: "Widget",
					Price:       "195.00",
					Quantity:    1,
				},
			},
		},
		AutoSend: true,
		Customer: blockchyp.Customer{
			CustomerRef:  "Customer reference string",
			FirstName:    "FirstName",
			LastName:     "LastName",
			CompanyName:  "Company Name",
			EmailAddress: "notifications@blockchypteam.m8r.co",
			SmsNumber:    "(123) 123-1231",
		},
	}

	response, err := client.SendPaymentLink(request)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Success {
		fmt.Println("Success")
	}

	fmt.Printf("Response: %+v\n", response)
}
