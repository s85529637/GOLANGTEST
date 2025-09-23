package models

type PartnerConfig struct {
	Partners []PartnerKey `yaml:"partnersjwt"`
}
type PartnerKey struct {
	PartnerID string `yaml:"partnerid"`
	Public    string `yaml:"public"`
	Private   string `yaml:"private"`
}
