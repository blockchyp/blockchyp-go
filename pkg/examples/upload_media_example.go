package main

import (
	"fmt"
	"log"
	"os"

	blockchyp "github.com/blockchyp/blockchyp-go/v2"
)

func uploadMediaExample() {
	// sample credentials
	creds := blockchyp.APICredentials{
		APIKey:      "YOUR_API_KEY",
		BearerToken: "YOUR_BEARER_TOKEN",
		SigningKey:  "YOUR_SIGNING_KEY",
	}

	// instantiate the client
	client := blockchyp.NewClient(creds)

	// setup request object
	request := blockchyp.UploadMetadata{
		FileName: "aviato.png",
		FileSize: 18843,
		UploadID: "<RANDOM ID>",
	}

	file, err := os.Open("filename.png")
	if err != nil {
		log.Fatal(err)
	}
	response, err := client.UploadMedia(request, file)

	if err != nil {
		log.Fatal(err)
	}

	//process the result
	if response.Success {
		fmt.Println("Success")
	}

	fmt.Printf("Response: %+v\n", response)
}
