package main

import (
	"fmt"
	"log"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func transactionHistoryExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.TransactionHistoryRequest{
		MaxResults: 10,
		BatchID:    "<BATCH ID>",
	}

	response, err := client.TransactionHistory(request)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Success {
		fmt.Println("Success")
	}

	fmt.Printf("Response: %+v\n", response)
}
