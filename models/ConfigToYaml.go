package models

type PartnerConfig struct {
	Partners struct {
		Public  string `yaml:"public"`
		Private string `yaml:"private"`
	} `yaml:"partners"`
}

// Partner 實際使用的公私鑰
type Partner struct {
	Public  string
	Private string
}
