package main

import (
	"fmt"
	"log"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func updateCustomerExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.UpdateCustomerRequest{
		Customer: blockchyp.Customer{
			ID:           "<CUSTOMER ID>",
			CustomerRef:  "Customer reference string",
			FirstName:    "FirstName",
			LastName:     "LastName",
			CompanyName:  "Company Name",
			EmailAddress: "notifications@blockchypteam.m8r.co",
			SmsNumber:    "(123) 123-1231",
		},
	}

	response, err := client.UpdateCustomer(request)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Success {
		fmt.Println("Success")
	}

	fmt.Printf("Response: %+v\n", response)
}
