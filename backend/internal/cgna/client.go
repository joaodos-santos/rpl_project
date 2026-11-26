package cgna

import (
	"context"
	"crypto/tls"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const DefaultPortalURL = "https://portal.cgna.intraer/sistemas/rpl"

var (
	successBlockRe = regexp.MustCompile(`(?is)<[^>]*class=["'][^"']*text-success[^"']*["'][^>]*>.*?<strong[^>]*>(.*?)</strong>`)
	stripTagsRe    = regexp.MustCompile(`<[^>]+>`)
)

// Status representa a informação obtida do Portal do CGNA.
type Status struct {
	Available bool   `json:"available"`
	Info      string `json:"info"`
	PortalURL string `json:"portalUrl"`
}

// Client consulta a disponibilidade do RPL mais recente no Portal do CGNA.
type Client struct {
	portalURL  string
	httpClient *http.Client
}

// NewClient cria um cliente HTTP com timeout curto e suporte ao certificado interno INTRAER.
func NewClient(portalURL string) *Client {
	if strings.TrimSpace(portalURL) == "" {
		portalURL = DefaultPortalURL
	}
	return &Client{
		portalURL: portalURL,
		httpClient: &http.Client{
			Timeout: 4 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Certificado interno INTRAER
			},
		},
	}
}

// FetchStatus consulta o portal e extrai o primeiro texto dentro de ".text-success strong".
func (c *Client) FetchStatus(ctx context.Context) Status {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.portalURL, nil)
	if err != nil {
		return Status{Available: false, Info: "Erro ao obter informação do Portal", PortalURL: c.portalURL}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Status{Available: false, Info: "Erro ao obter informação do Portal", PortalURL: c.portalURL}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Status{Available: false, Info: "Erro ao obter informação do Portal", PortalURL: c.portalURL}
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return Status{Available: false, Info: "Erro ao obter informação do Portal", PortalURL: c.portalURL}
	}

	if match := successBlockRe.FindSubmatch(body); len(match) == 2 {
		cleaned := strings.TrimSpace(html.UnescapeString(stripTagsRe.ReplaceAllString(string(match[1]), "")))
		if cleaned != "" {
			return Status{Available: true, Info: cleaned, PortalURL: c.portalURL}
		}
	}

	return Status{Available: false, Info: "", PortalURL: c.portalURL}
}
