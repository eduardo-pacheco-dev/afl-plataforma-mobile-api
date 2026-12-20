package database

import (
	"log"

	"afl-plataforma-mobile-api/internal/models"

	"gorm.io/gorm"
)

// SeedERBs cadastra estações de exemplo quando a tabela de ERBs está vazia.
// É idempotente: se já existir pelo menos uma estação cadastrada, não faz nada.
func SeedERBs(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.ERB{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	stations := sampleERBs()
	if err := db.Create(&stations).Error; err != nil {
		return err
	}
	log.Printf("%d estações ERB de exemplo criadas", len(stations))
	return nil
}

func float64Ptr(value float64) *float64 {
	return &value
}

// sampleERBs retorna um conjunto realista de estações de rádio base
// cobrindo várias UFs, operadoras, tecnologias e status.
func sampleERBs() []models.ERB {
	return []models.ERB{
		{
			Code:         "ERB-SP-0001",
			SiteID:       "SP-VMAR-001",
			EndID:        "END-SP-01001",
			OperatorName: "Vivo",
			Technologies: []string{"4G", "5G"},
			Status:       models.ERBStatusActive,
			Municipality: "São Paulo",
			UF:           "SP",
			Latitude:     float64Ptr(-23.5893),
			Longitude:    float64Ptr(-46.6341),
			Address:      "Rua Domingos de Morais, 1200 - Vila Mariana",
			Notes:        "",
		},
		{
			Code:         "ERB-SP-0002",
			SiteID:       "SP-PAUL-014",
			EndID:        "END-SP-02004",
			OperatorName: "Claro",
			Technologies: []string{"4G"},
			Status:       models.ERBStatusMaintenance,
			Municipality: "São Paulo",
			UF:           "SP",
			Latitude:     float64Ptr(-23.5631),
			Longitude:    float64Ptr(-46.6544),
			Address:      "Av. Paulista, 1500 - Bela Vista",
			Notes:        "Substituição de módulo rádio agendada.",
		},
		{
			Code:         "ERB-SP-0003",
			SiteID:       "SP-CAMP-021",
			EndID:        "END-SP-03007",
			OperatorName: "TIM",
			Technologies: []string{"3G", "4G"},
			Status:       models.ERBStatusActive,
			Municipality: "Campinas",
			UF:           "SP",
			Latitude:     float64Ptr(-22.9056),
			Longitude:    float64Ptr(-47.0608),
			Address:      "Av. Francisco Glicério, 890 - Centro",
			Notes:        "",
		},
		{
			Code:         "ERB-RJ-0001",
			SiteID:       "RJ-COPA-004",
			EndID:        "END-RJ-00750",
			OperatorName: "TIM",
			Technologies: []string{"2G", "3G", "4G"},
			Status:       models.ERBStatusActive,
			Municipality: "Rio de Janeiro",
			UF:           "RJ",
			Latitude:     float64Ptr(-22.9719),
			Longitude:    float64Ptr(-43.1825),
			Address:      "Av. Atlântica, 2100 - Copacabana",
			Notes:        "",
		},
		{
			Code:         "ERB-RJ-0002",
			SiteID:       "RJ-BARR-011",
			EndID:        "END-RJ-01120",
			OperatorName: "Claro",
			Technologies: []string{"4G", "5G"},
			Status:       models.ERBStatusPlanned,
			Municipality: "Rio de Janeiro",
			UF:           "RJ",
			Latitude:     float64Ptr(-23.0011),
			Longitude:    float64Ptr(-43.3586),
			Address:      "Av. das Américas, 5000 - Barra da Tijuca",
			Notes:        "Implantação 5G prevista para o próximo trimestre.",
		},
		{
			Code:         "ERB-MG-0001",
			SiteID:       "MG-SAVA-002",
			EndID:        "END-MG-00320",
			OperatorName: "Vivo",
			Technologies: []string{"4G", "5G"},
			Status:       models.ERBStatusActive,
			Municipality: "Belo Horizonte",
			UF:           "MG",
			Latitude:     float64Ptr(-19.9386),
			Longitude:    float64Ptr(-43.9336),
			Address:      "Av. Getúlio Vargas, 800 - Savassi",
			Notes:        "",
		},
		{
			Code:         "ERB-BA-0001",
			SiteID:       "BA-PELO-001",
			EndID:        "END-BA-00180",
			OperatorName: "Claro",
			Technologies: []string{"3G", "4G"},
			Status:       models.ERBStatusInactive,
			Municipality: "Salvador",
			UF:           "BA",
			Latitude:     float64Ptr(-12.9735),
			Longitude:    float64Ptr(-38.5087),
			Address:      "Largo do Pelourinho, s/n",
			Notes:        "Desativada temporariamente para obra no local.",
		},
		{
			Code:         "ERB-DF-0001",
			SiteID:       "DF-ASSA-003",
			EndID:        "END-DF-00030",
			OperatorName: "Vivo",
			Technologies: []string{"4G"},
			Status:       models.ERBStatusActive,
			Municipality: "Brasília",
			UF:           "DF",
			Latitude:     float64Ptr(-15.7942),
			Longitude:    float64Ptr(-47.8822),
			Address:      "SBS Quadra 2, Bloco A - Asa Sul",
			Notes:        "",
		},
		{
			Code:         "ERB-RS-0001",
			SiteID:       "RS-POAL-005",
			EndID:        "END-RS-00450",
			OperatorName: "TIM",
			Technologies: []string{"4G", "5G"},
			Status:       models.ERBStatusActive,
			Municipality: "Porto Alegre",
			UF:           "RS",
			Latitude:     float64Ptr(-30.0346),
			Longitude:    float64Ptr(-51.2177),
			Address:      "Av. Assis Brasil, 3522 - Passo d'Areia",
			Notes:        "",
		},
		{
			Code:         "ERB-PR-0001",
			SiteID:       "PR-BATL-006",
			EndID:        "END-PR-00510",
			OperatorName: "Claro",
			Technologies: []string{"3G", "4G", "5G"},
			Status:       models.ERBStatusMaintenance,
			Municipality: "Curitiba",
			UF:           "PR",
			Latitude:     float64Ptr(-25.4284),
			Longitude:    float64Ptr(-49.2733),
			Address:      "Av. Sete de Setembro, 4000 - Batel",
			Notes:        "Manutenção preventiva em andamento.",
		},
	}
}
