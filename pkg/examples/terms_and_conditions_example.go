package main

import (
	"fmt"
	"log"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func termsAndConditionsExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.TermsAndConditionsRequest{
		Test:         true,
		TerminalName: "Test Terminal",

		// Alias for a Terms and Conditions template configured in the BlockChyp dashboard.
		TCAlias: "hippa",

		// Name of the contract or document if not using an alias.
		TCName: "HIPPA Disclosure",

		// Full text of the contract or disclosure if not using an alias.
		TCContent: "Full contract text",

		// file format for the signature image.
		SigFormat: blockchyp.SignatureFormatPNG,

		// width of the signature image in pixels.
		SigWidth: 200,

		// Whether or not a signature is required. Defaults to true.
		SigRequired: true,
	}

	response, err := client.TermsAndConditions(request)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Success {
		fmt.Println("Success")
	}

	fmt.Printf("Response: %+v\n", response)
}
