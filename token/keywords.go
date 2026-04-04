package token

var keywords = map[string]TokenType{
	"impressions": IMPRESSIONS,
	"clicks":      CLICKS,
	"orders":      ORDERS,
	"sales":       SALES,
	"spend":       SPEND,
	"cpc":         CPC,
	"ctr":         CTR,
	"acos":        ACOS,
	"roas":        ROAS,
	"default":     DEFAULT,
}

// LookupKeyword returns the corresponding token to a keyword, and ILLEGAL
// if not a valid keyword
func LookupKeyword(keyword string) TokenType {
	if tok, ok := keywords[keyword]; ok {
		return tok
	}
	return ILLEGAL
}
