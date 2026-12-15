package config

func ResolveChaincodes(config Config) []Chaincode {
	items := ChaincodesByName(config)
	chaincodes := make([]Chaincode, 0, len(items))

	for _, chaincode := range items {
		chaincodes = append(chaincodes, chaincode)
	}

	return chaincodes
}

func ChaincodesByName(config Config) map[string]Chaincode {
	chaincodes := make(map[string]Chaincode)

	for _, channel := range config.Channels {
		for _, chaincode := range channel.Chaincodes {
			if _, exists := chaincodes[chaincode.Name]; !exists {
				chaincodes[chaincode.Name] = chaincode
			}
		}
	}

	return chaincodes
}

func ProfilesByName(config Config) map[string]Profile {
	profiles := make(map[string]Profile)

	for _, profile := range config.Profiles {
		profiles[profile.Name] = profile
	}

	return profiles
}
