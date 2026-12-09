package main

import (
	"fmt"
	"log"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func cardMetadataExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.CardMetadataRequest{
		Test:         true,
		TerminalName: "Test Terminal",
	}

	response, err := client.CardMetadata(request)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Success {
		fmt.Println("success")
	}

	fmt.Printf("Response: %+v\n", response)
}
