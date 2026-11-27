package model

import "strings"

// BuiltInRegions are the regions written on first start (ADR P3 in
// docs/development/design-system/policy; the owner chose more than EU, EEA and DACH without
// naming them): the continents and the common political and geographic
// groupings that do not change by the week. Political lists that do
// (sanctions, alliances) are left to the operator. Each is an ordinary
// object afterwards: changed or deleted like any region.
var BuiltInRegions = []struct {
	Name, Description, Countries string
}{
	{"eu", "European Union (27 members)", "AT BE BG CY CZ DE DK EE ES FI FR GR HR HU IE IT LT LU LV MT NL PL PT RO SE SI SK"},
	{"eea", "European Economic Area: the EU, Iceland, Liechtenstein and Norway", "AT BE BG CY CZ DE DK EE ES FI FR GR HR HU IE IT LT LU LV MT NL PL PT RO SE SI SK IS LI NO"},
	{"efta", "European Free Trade Association", "CH IS LI NO"},
	{"schengen", "Schengen area", "AT BE BG CH CZ DE DK EE ES FI FR GR HR HU IS IT LI LT LU LV MT NL NO PL PT RO SE SI SK"},
	{"dach", "Germany, Austria and Switzerland", "DE AT CH"},
	{"benelux", "Belgium, the Netherlands and Luxembourg", "BE NL LU"},
	{"nordics", "The Nordic countries with the Faroe Islands, Greenland and Åland", "DK FI IS NO SE FO GL AX"},
	{"africa", "Africa", "DZ AO BJ BW BF BI CV CM CF TD KM CD CG CI DJ EG GQ ER SZ ET GA GM GH GN GW KE LS LR LY MG MW ML MR MU YT MA MZ NA NE NG RE RW SH ST SN SC SL SO ZA SS SD TZ TG TN UG EH ZM ZW"},
	{"antarctica", "Antarctica and the southern islands", "AQ BV GS HM TF"},
	{"asia", "Asia", "AF AM AZ BH BD BT BN KH CN GE HK IN ID IR IQ IL JP JO KZ KW KG LA LB MO MY MV MN MM NP KP OM PK PS PH QA SA SG KR LK SY TW TJ TH TL TR TM AE UZ VN YE IO CC CX"},
	{"europe", "Europe", "AD AL AT AX BA BE BG BY CH CY CZ DE DK EE ES FI FO FR GB GG GI GR HR HU IE IM IS IT JE LI LT LU LV MC MD ME MK MT NL NO PL PT RO RS RU SE SI SJ SK SM UA VA XK"},
	{"north-america", "North America, Central America and the Caribbean", "AG AI AW BB BL BM BQ BS BZ CA CR CU CW DM DO GD GL GP GT HN HT JM KN KY LC MF MQ MS MX NI PA PM PR SV SX TC TT US VC VG VI"},
	{"south-america", "South America", "AR BO BR CL CO EC FK GF GY PE PY SR UY VE"},
	{"oceania", "Oceania", "AS AU CK FJ FM GU KI MH MP NC NF NR NU NZ PF PG PN PW SB TK TO TV UM VU WF WS"},
}

// RegionCountries splits a built-in region's countries.
func RegionCountries(s string) []string { return strings.Fields(s) }
