package util

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/rs/zerolog/log"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/amanhigh/go-fun/models/config"
)

const HREF = "href"

type Page struct {
	Document *goquery.Document
}

func NewPageUsingClient(rawUrl string, client *resty.Client) (page *Page) {
	response := ""
	// BUG: [MEDIUM] SetResult does not populate the string for text/html responses, so the actual HTML body is discarded and an empty document is parsed.
	if _, err := client.R().SetResult(&response).Get(rawUrl); err == nil {
		if root, parseErr := html.Parse(strings.NewReader(response)); parseErr == nil {
			doc := goquery.NewDocumentFromNode(root)
			doc.Url, _ = url.Parse(rawUrl)
			page = &Page{}
			page.Document = doc
		} else {
			log.Error().Err(err).Msg("Error Parsing Response")
		}
	} else {
		log.Error().Str("URL", rawUrl).Err(err).Msg("Error Querying URL")
	}
	return
}

func NewPage(url string) *Page {
	client := resty.New().
		SetTimeout(config.DefaultHttpConfig.RequestTimeout)

	response, err := client.R().Get(url)
	if err != nil {
		log.Fatal().Str("URL", url).Err(err).Msg("Unable to create page")
		return nil
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(response.String()))
	if err != nil {
		log.Fatal().Str("URL", url).Err(err).Msg("Unable to parse page")
		return nil
	}

	return &Page{Document: doc}
}

func (p *Page) ParseAnchor(anchor *goquery.Selection) (text, link string) {
	var ok bool
	text = anchor.Text()
	if link, ok = anchor.Attr(HREF); ok {
		// BUG: [MEDIUM] Documents created by NewPage have no URL, causing a nil-pointer panic when ParseAnchor resolves an href.
		link = fmt.Sprintf("https://%v%v", p.Document.Url.Host, link)
	}
	return
}

func ParseCookies(rawCookies string) (cookies []*http.Cookie) {
	header := http.Header{}
	header.Add("Cookie", rawCookies)
	request := http.Request{Header: header}
	cookies = request.Cookies()
	return
}
