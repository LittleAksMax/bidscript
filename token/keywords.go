package token

var keywords = map[string]TokenType{
	"impressions": IMPRESSIONS,
	"clicks":      CLICKS,
	"orders":      ORDERS,
	"sales":       SALES,
	"cpc":         CPC,
	"ctr":         CTR,
	"acos":        ACOS,
	"roas":        ROAS,
	"default":     DEFAULT,
}

func LookupKeyword(keyword string) TokenType {
	if tok, ok := keywords[keyword]; ok {
		return tok
	}
	return ILLEGAL
}
