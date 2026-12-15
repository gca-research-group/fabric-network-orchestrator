package spec

type PolicyType string

const (
	Signature    PolicyType = "Signature"
	ImplicitMeta PolicyType = "ImplicitMeta"
)

type Policy struct {
	Type PolicyType `yaml:"type" json:"type" toml:"type"`
	Rule string     `yaml:"rule" json:"rule" toml:"rule"`
}

type Policies map[string]Policy

type OrganizationPolicies struct {
	Application Policies `yaml:"application,omitempty" json:"application,omitempty" toml:"application,omitempty"`
	Orderer     Policies `yaml:"orderer,omitempty" json:"orderer,omitempty" toml:"orderer,omitempty"`
}

type ProfilePolicies struct {
	Channel     Policies `yaml:"channel,omitempty" json:"channel,omitempty" toml:"channel,omitempty"`
	Application Policies `yaml:"application,omitempty" json:"application,omitempty" toml:"application,omitempty"`
	Orderer     Policies `yaml:"orderer,omitempty" json:"orderer,omitempty" toml:"orderer,omitempty"`
}
