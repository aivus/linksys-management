package main

import (
	"fmt"
	"log"

	"github.com/reujab/linksys"
)

func main() {
	// Replace with your router's IP, username, and password
	client := linksys.NewClient()
	client.Endpoint = "http://192.168.0.1/JNAP/"
	err := client.Authorize("password") // Replace with your router's password
	if err != nil {
		log.Fatalf("Failed to authorize router: %v", err)
		return
	}

	var resp map[string]interface{}
	err = client.MakeRequest("firewall/SetPortRangeForwardingRules", map[string]interface{}{
		"rules": []interface{}{},
	}, resp)
	if err != nil {
		log.Fatalf("Error: %v", err)
		return
	}

	fmt.Printf("Response: %+v\n", resp)

	fmt.Println("Done")
}
