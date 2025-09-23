package config

import (
	"fmt"
	"log"
	"os"

	"github.com/golang-jwt/jwt/v5"
	"gopkg.in/yaml.v3"
	"gotest/models"
)

var PartnerMap map[string]*Partner

// LoadConfig 讀 YAML 並把所有 partner 解析到 map 裡
func LoadConfig(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Failed to read YAML: %v", err)
	}

	var cfg PartnerConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("Failed to parse YAML: %v", err)
	}

	PartnerMap = make(map[string]*Partner)
	for _, p := range cfg.Partners {
		privKey, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(p.Private))
		if err != nil {
			log.Fatalf("Failed to parse private key for %s: %v", p.PartnerID, err)
		}
		pubKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(p.Public))
		if err != nil {
			log.Fatalf("Failed to parse public key for %s: %v", p.PartnerID, err)
		}

		PartnerMap[p.PartnerID] = &Partner{
			PartnerID:  p.PartnerID,
			PrivateKey: privKey,
			PublicKey:  pubKey,
		}
	}
}

// GetPartner 從 map 裡取得 partner
func GetPartner(partnerID string) (*Partner, error) {
	p, ok := PartnerMap[partnerID]
	if !ok {
		return nil, fmt.Errorf("partnerID %s not found", partnerID)
	}
	return p, nil
}
