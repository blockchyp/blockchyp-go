package main

import (
	"fmt"
	"log"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func updateBrandingAssetExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.BrandingAsset{
		MediaID:   "<MEDIA ID>",
		Padded:    true,
		Ordinal:   10,
		StartDate: "01/06/2021",
		StartTime: "14:00",
		EndDate:   "11/05/2024",
		EndTime:   "16:00",
		Notes:     "Test Branding Asset",
		Preview:   false,
		Enabled:   true,
	}

	response, err := client.UpdateBrandingAsset(request)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Success {
		fmt.Println("Success")
	}

	fmt.Printf("Response: %+v\n", response)
}
