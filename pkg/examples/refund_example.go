package main

import (
	"fmt"
	"log"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func refundExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.RefundRequest{
		TransactionID: "<PREVIOUS TRANSACTION ID>",

		// Optional amount for partial refunds.
		Amount: "5.00",
	}

	response, err := client.Refund(request)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Approved {
		fmt.Println("approved")
	}

	fmt.Printf("Response: %+v\n", response)
}
