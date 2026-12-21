package domain

// Regiões do mundo da busca ("Pelo mundo"), na ordem da tela. O app traduz o código.
const (
	SouthAmerica            = "south_america"
	CentralAmericaCaribbean = "central_america_caribbean"
	NorthAmerica            = "north_america"
	WesternEurope           = "western_europe"
	EasternEurope           = "eastern_europe"
	MiddleEastAfrica        = "middle_east_africa"
	SouthCentralAsia        = "south_central_asia"
	SoutheastAsia           = "southeast_asia"
	EastAsia                = "east_asia"
	Oceania                 = "oceania"
)

// WorldRegions são as regiões na ordem da tela.
var WorldRegions = []string{
	SouthAmerica, CentralAmericaCaribbean, NorthAmerica, WesternEurope, EasternEurope,
	MiddleEastAfrica, SouthCentralAsia, SoutheastAsia, EastAsia, Oceania,
}

// worldRegionOf agrupa os países (ISO 3166-1) pelas regiões da busca, a partir das sub-regiões da
// ONU (M49). O Oriente Médio vai com a África e a Rússia com a Europa Oriental, como no design.
var worldRegionOf = func() map[string]string {
	groups := map[string]string{
		SouthAmerica:            "AR BO BR CL CO EC FK GF GY PE PY SR UY VE",
		CentralAmericaCaribbean: "AG AI AW BB BL BQ BS BZ CR CU CW DM DO GD GP GT HN HT JM KN KY LC MF MQ MS NI PA PR SV SX TC TT VC VG VI",
		NorthAmerica:            "BM CA GL MX PM US",
		WesternEurope:           "AD BE CH DE DK ES FI FO FR GB GG GI IE IM IS IT JE LI LU MC MT NL NO PT SE SM VA AX",
		EasternEurope:           "AL AT BA BG BY CY CZ EE GR HR HU LT LV MD ME MK PL RO RS RU SI SK UA XK",
		MiddleEastAfrica: "AE AM AZ BH GE IL IQ IR JO KW LB OM PS QA SA SY TR YE " +
			"AO BF BI BJ BW CD CF CG CI CM CV DJ DZ EG EH ER ET GA GH GM GN GQ GW KE KM LR LS LY MA MG ML MR MU MW MZ " +
			"NA NE NG RE RW SC SD SH SL SN SO SS ST SZ TD TG TN TZ UG YT ZA ZM ZW",
		SouthCentralAsia: "AF BD BT IN KG KZ LK MV NP PK TJ TM UZ",
		SoutheastAsia:    "BN ID KH LA MM MY PH SG TH TL VN",
		EastAsia:         "CN HK JP KP KR MN MO TW",
		Oceania:          "AS AU CK FJ FM GU KI MH MP NC NF NR NU NZ PF PG PN PW SB TK TO TV VU WF WS",
	}
	out := map[string]string{}
	for region, codes := range groups {
		for i := 0; i+2 <= len(codes); i += 3 {
			out[codes[i:i+2]] = region
		}
	}
	return out
}()

// WorldRegion diz a região do mundo de um país. Vazio se o país não está na lista.
func WorldRegion(countryCode string) string { return worldRegionOf[countryCode] }
