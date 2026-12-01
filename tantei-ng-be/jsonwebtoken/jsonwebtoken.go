package jsonwebtoken

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

var PriKey *ecdsa.PrivateKey

func ParsePrivateKey() (*ecdsa.PrivateKey, error) {
	privateKey := os.Getenv("PRIVATE_KEY")

	block, _ := pem.Decode([]byte(privateKey))

	if block == nil {
		return nil, fmt.Errorf("Invalid Private Key!")
	}

	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)

	if err != nil {
		return nil, err
	}

	ecKey, ok := parsed.(*ecdsa.PrivateKey)

	if !ok {
		return nil, fmt.Errorf("Invalid Private Key format!")
	}

	return ecKey, nil
}

func GenerateKeyPairs() {
	var err error

	// PriKey, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)

	// priDER, err := x509.MarshalECPrivateKey(PriKey)

	PriKey, err = ParsePrivateKey()

	if err != nil {
		panic(err)
	}

	// pubDER, err := x509.MarshalPKIXPublicKey(&PriKey.PublicKey)

	// if err != nil {
	// 	panic(err)
	// }

	// priPEM := pem.EncodeToMemory(&pem.Block{
	// 	Type:  "PRIVATE KEY",
	// 	Bytes: priDER,
	// })

	// pubPEM := pem.EncodeToMemory(&pem.Block{
	// 	Type:  "PUBLIC KEY",
	// 	Bytes: pubDER,
	// })

	// fmt.Printf("%s\n", pubPEM)
	// fmt.Printf("%s\n", priPEM)
}
