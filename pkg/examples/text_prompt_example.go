package main

import (
	"fmt"
	"log"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func textPromptExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.TextPromptRequest{
		Test:         true,
		TerminalName: "Test Terminal",

		// Type of prompt. Can be 'email', 'phone', 'customer-number', or 'rewards-number'.
		PromptType: blockchyp.PromptTypeEmail,
	}

	response, err := client.TextPrompt(request)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Success {
		fmt.Println("Success")
	}

	fmt.Printf("Response: %+v\n", response)
}
