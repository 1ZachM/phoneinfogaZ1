package remote

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/sundowndev/phoneinfoga/v2/lib/number"
)

const OSINTLinks = "osintlinks"

type osintLinksScanner struct{}

type OSINTLink struct {
	Source string `json:"source" console:"Source"`
	URL    string `json:"url" console:"URL"`
}

type OSINTLinksScannerResponse struct {
	CallerIDAndSpam     []OSINTLink `json:"caller_id_and_spam" console:"Caller ID & Spam"`
	MessagingAndSocial  []OSINTLink `json:"messaging_and_social" console:"Messaging & Social"`
	SearchEngines       []OSINTLink `json:"search_engines" console:"Search Engines"`
	RegionalDirectories []OSINTLink `json:"regional_directories" console:"Regional Directories"`
}

func NewOSINTLinksScanner() Scanner {
	return &osintLinksScanner{}
}

func (s *osintLinksScanner) Name() string {
	return OSINTLinks
}

func (s *osintLinksScanner) Description() string {
	return "Direct worldwide lookup links across global caller ID, spam/scam databases, messaging apps, search engines, and country-specific directories — no API key required."
}

func (s *osintLinksScanner) DryRun(_ number.Number, _ ScannerOptions) error {
	return nil
}

func tellowsDomain(country string) string {
	switch strings.ToUpper(country) {
	case "GB":
		return "www.tellows.co.uk"
	case "DE":
		return "www.tellows.de"
	case "FR":
		return "www.tellows.fr"
	case "ES":
		return "www.tellows.es"
	case "IT":
		return "www.tellows.it"
	case "AU":
		return "www.tellows.com.au"
	case "CA":
		return "www.tellows.ca"
	case "JP":
		return "www.tellows.jp"
	case "BR":
		return "www.tellows.com.br"
	case "IN":
		return "www.tellows.in"
	case "NL":
		return "www.tellows.nl"
	case "PL":
		return "www.tellows.pl"
	case "MX":
		return "www.tellows.mx"
	case "AT":
		return "www.tellows.at"
	case "CH":
		return "www.tellows.ch"
	case "SE":
		return "www.tellows.se"
	default:
		return "www.tellows.com"
	}
}

func regionalLinks(n number.Number) []OSINTLink {
	cc := strings.ToUpper(n.Country)
	raw := url.PathEscape(n.RawLocal)
	intl := url.PathEscape(n.International)
	e164 := url.QueryEscape(n.E164)

	switch cc {
	case "US":
		return []OSINTLink{
			{Source: "Whitepages (US)", URL: fmt.Sprintf("https://www.whitepages.com/phone/1-%s", raw)},
			{Source: "FastPeopleSearch (US)", URL: fmt.Sprintf("https://www.fastpeoplesearch.com/%s", raw)},
			{Source: "USPhoneBook (US)", URL: fmt.Sprintf("https://www.usphonebook.com/%s", raw)},
			{Source: "800notes Spam Lookup (US)", URL: fmt.Sprintf("https://800notes.com/Phone.aspx/%s", raw)},
			{Source: "TruePeopleSearch (US)", URL: fmt.Sprintf("https://www.truepeoplesearch.com/resultphone?phoneno=%s", raw)},
		}
	case "CA":
		return []OSINTLink{
			{Source: "Canada411", URL: fmt.Sprintf("https://www.canada411.ca/search/?stype=re&what=%s", raw)},
			{Source: "YellowPages.ca Reverse", URL: fmt.Sprintf("https://www.yellowpages.ca/search/si/1/%s/Canada", raw)},
			{Source: "800notes", URL: fmt.Sprintf("https://800notes.com/Phone.aspx/%s", raw)},
		}
	case "GB":
		return []OSINTLink{
			{Source: "Who-Called.co.uk (UK)", URL: fmt.Sprintf("https://who-called.co.uk/Number/%s", raw)},
			{Source: "ShouldIAnswer UK", URL: fmt.Sprintf("https://www.shouldianswer.co.uk/phone-number/%s", raw)},
			{Source: "192.com Directory (UK)", URL: fmt.Sprintf("https://www.192.com/atoz/people/%s/", raw)},
		}
	case "FR":
		return []OSINTLink{
			{Source: "PagesJaunes Annuaire Inversé (FR)", URL: fmt.Sprintf("https://www.pagesjaunes.fr/annuaireinverse/recherche?quoiqui=%s", raw)},
			{Source: "NumeroInconnu.fr (FR)", URL: fmt.Sprintf("https://www.numeroinconnu.fr/numero/%s", raw)},
			{Source: "Signal-Arnaques (FR)", URL: fmt.Sprintf("https://www.signal-arnaques.com/?q=%s", raw)},
		}
	case "DE":
		return []OSINTLink{
			{Source: "DasTelefonbuch Rückwärtssuche (DE)", URL: fmt.Sprintf("https://www.dastelefonbuch.de/R%%C3%%BCckw%%C3%%A4rts-Suche/%s", raw)},
			{Source: "Das Örtliche (DE)", URL: fmt.Sprintf("https://www.dasoertliche.de/Controller?form_name=search_inv&ph=%s", raw)},
			{Source: "WemGehört (DE)", URL: fmt.Sprintf("https://www.wemgehoert.de/nummer/%s", raw)},
		}
	case "AU":
		return []OSINTLink{
			{Source: "ReverseAustralia (AU)", URL: fmt.Sprintf("https://www.reverseaustralia.com/lookup/%s/", raw)},
			{Source: "WhitePages AU", URL: fmt.Sprintf("https://www.whitepages.com.au/search?q=%s", raw)},
		}
	case "IN":
		return []OSINTLink{
			{Source: "Truecaller India", URL: fmt.Sprintf("https://www.truecaller.com/search/in/%s", raw)},
			{Source: "FindAndTrace (IN)", URL: fmt.Sprintf("https://www.findandtrace.com/trace-mobile-number-location?mobilenumber=%s", raw)},
		}
	case "BR":
		return []OSINTLink{
			{Source: "Quem Perturba (BR)", URL: fmt.Sprintf("https://www.quemperturba.com.br/numero/%s", raw)},
			{Source: "ConsultaNumero (BR)", URL: fmt.Sprintf("https://www.consultanumero.info/%s", raw)},
		}
	case "ES":
		return []OSINTLink{
			{Source: "ListaSpam (ES)", URL: fmt.Sprintf("https://www.listaspam.com/busca.php?Telefono=%s", raw)},
			{Source: "Páginas Amarillas (ES)", URL: fmt.Sprintf("https://www.paginasamarillas.es/search/all-ac/all-ma/all-pr/all-is/all-ci/all-ba/all-pu/all-nc/1?what=%s", raw)},
		}
	case "IT":
		return []OSINTLink{
			{Source: "Tellows Italia", URL: fmt.Sprintf("https://www.tellows.it/num/%s", raw)},
			{Source: "ChiStaChiamando (IT)", URL: fmt.Sprintf("https://www.chistachiamando.it/numero/%s", raw)},
		}
	case "JP":
		return []OSINTLink{
			{Source: "JPNumber (JP)", URL: fmt.Sprintf("https://www.jpnumber.com/searchnumber.do?number=%s", raw)},
			{Source: "Telnavi (JP)", URL: fmt.Sprintf("https://www.telnavi.jp/phone/%s", raw)},
		}
	case "NL":
		return []OSINTLink{
			{Source: "WieHeeftGebeld (NL)", URL: fmt.Sprintf("https://www.wieheeftgebeld.nl/nummer/%s", raw)},
			{Source: "Telefoonboek (NL)", URL: fmt.Sprintf("https://www.telefoonboek.nl/omgekeerd-zoeken/%s/", raw)},
		}
	default:
		return []OSINTLink{
			{Source: "Truecaller Global Search", URL: fmt.Sprintf("https://www.truecaller.com/search/%s/%s", strings.ToLower(cc), raw)},
			{Source: "Sync.me International", URL: fmt.Sprintf("https://sync.me/search/?number=%s", e164)},
			{Source: "SpamCalls International", URL: fmt.Sprintf("https://spamcalls.net/en/number/%s", intl)},
		}
	}
}

func (s *osintLinksScanner) Run(n number.Number, _ ScannerOptions) (interface{}, error) {
	ccLower := strings.ToLower(n.Country)
	e164Esc := url.QueryEscape(n.E164)
	intlPath := url.PathEscape(n.International)
	rawPath := url.PathEscape(n.RawLocal)
	exactQuery := url.QueryEscape(fmt.Sprintf(`"%s" OR "%s" OR "%s"`, n.E164, n.International, n.RawLocal))

	callerID := []OSINTLink{
		{Source: "Truecaller", URL: fmt.Sprintf("https://www.truecaller.com/search/%s/%s", ccLower, rawPath)},
		{Source: "Sync.me", URL: fmt.Sprintf("https://sync.me/search/?number=%s", e164Esc)},
		{Source: "Tellows Spam Score", URL: fmt.Sprintf("https://%s/num/%s", tellowsDomain(n.Country), url.PathEscape(n.E164))},
		{Source: "SpamCalls.net", URL: fmt.Sprintf("https://spamcalls.net/en/number/%s", intlPath)},
		{Source: "ShouldIAnswer", URL: fmt.Sprintf("https://www.shouldianswer.com/phone-number/%s", intlPath)},
		{Source: "NumLookup.com", URL: fmt.Sprintf("https://www.numlookup.com/phone-lookup/%s", intlPath)},
		{Source: "WhoCallsMe", URL: fmt.Sprintf("https://whocallsme.com/Phone-Number.aspx/%s", intlPath)},
	}

	messaging := []OSINTLink{
		{Source: "WhatsApp Direct Check", URL: fmt.Sprintf("https://wa.me/%s", intlPath)},
		{Source: "Telegram Direct Check", URL: fmt.Sprintf("https://t.me/+%s", intlPath)},
		{Source: "Facebook Search", URL: fmt.Sprintf("https://www.facebook.com/search/top/?q=%s", e164Esc)},
		{Source: "LinkedIn Search", URL: fmt.Sprintf("https://www.linkedin.com/search/results/all/?keywords=%s", e164Esc)},
		{Source: "X (Twitter) Search", URL: fmt.Sprintf("https://x.com/search?q=%s", e164Esc)},
		{Source: "Reddit Search", URL: fmt.Sprintf("https://www.reddit.com/search/?q=%s", e164Esc)},
	}

	searchEngines := []OSINTLink{
		{Source: "DuckDuckGo", URL: fmt.Sprintf("https://duckduckgo.com/?q=%s", exactQuery)},
		{Source: "Bing", URL: fmt.Sprintf("https://www.bing.com/search?q=%s", exactQuery)},
		{Source: "Yandex (Global/CIS)", URL: fmt.Sprintf("https://yandex.com/search/?text=%s", exactQuery)},
		{Source: "Brave Search", URL: fmt.Sprintf("https://search.brave.com/search?q=%s", exactQuery)},
		{Source: "Google Exact Match", URL: fmt.Sprintf("https://www.google.com/search?q=%s", exactQuery)},
	}

	return OSINTLinksScannerResponse{
		CallerIDAndSpam:     callerID,
		MessagingAndSocial:  messaging,
		SearchEngines:       searchEngines,
		RegionalDirectories: regionalLinks(n),
	}, nil
}
