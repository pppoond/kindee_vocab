package main

import (
	"fmt"
	"log"

	wp "github.com/SherClockHolmes/webpush-go"
)

func main() {
	privateKey, publicKey, err := wp.GenerateVAPIDKeys()
	if err != nil {
		log.Fatalf("failed to generate VAPID keys: %v", err)
	}
	fmt.Printf("VAPID_PUBLIC_KEY=%s\n", publicKey)
	fmt.Printf("VAPID_PRIVATE_KEY=%s\n", privateKey)
}
