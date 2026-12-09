package main

import (
	"fmt"
	"log"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func updateTransactionDisplayExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.TransactionDisplayRequest{
		Test:         true,
		TerminalName: "Test Terminal",
		Transaction: &blockchyp.TransactionDisplayTransaction{
			Subtotal: "60.00",
			Tax:      "5.00",
			Total:    "65.00",
			Items: []*blockchyp.TransactionDisplayItem{
				&blockchyp.TransactionDisplayItem{
					Description: "Leki Trekking Poles",
					Price:       "35.00",
					Quantity:    2,
					Extended:    "70.00",
					Discounts: []*blockchyp.TransactionDisplayDiscount{
						&blockchyp.TransactionDisplayDiscount{
							Description: "memberDiscount",
							Amount:      "10.00",
						},
					},
				},
			},
		},
	}

	response, err := client.UpdateTransactionDisplay(request)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Success {
		fmt.Println("Success")
	}

	fmt.Printf("Response: %+v\n", response)
}
