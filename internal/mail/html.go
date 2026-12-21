package mail

import (
	"bytes"
	"html/template"
	"regexp"
	"strings"

	"github.com/a1i6ek/iam/internal/model"
)

// Brand is what heads every email: the organisation's name and logo, as the
// panel's General settings set them. These are their only use.
type Brand struct {
	Name string
	// LogoURL is the logo's public address at the issuer, by its version, so
	// a mail client may keep it; "" while there is none. Linked rather than
	// attached, so a sign-in code's email stays small.
	LogoURL string
}

func (b Brand) empty() bool {
	return b.Name == "" && b.LogoURL == ""
}

// BrandOf is the organisation's brand, its logo addressed under signInURL,
// where the sign-in pages pass the auth API on.
func BrandOf(organization *model.Organization, signInURL string) Brand {
	brand := Brand{Name: organization.Name}
	if path := organization.LogoPath(); path != "" {
		brand.LogoURL = strings.TrimRight(signInURL, "/") + path
	}
	return brand
}

// block is one paragraph of a message's text, as the HTML sets it.
type block struct {
	// Code is a paragraph that is a code alone, set large to copy.
	Code string
	// Lines are a paragraph's lines, each text or a link.
	Lines []line
}

type line struct {
	Text string
	Link string
}

var (
	codePattern = regexp.MustCompile(`^[0-9A-Z]{4,12}$`)
	linkPattern = regexp.MustCompile(`^https?://\S+$`)
)

// blocksOf reads the plain text the way it is written: paragraphs apart by a
// blank line, a code alone in its paragraph, a link alone on its line.
func blocksOf(body string) []block {
	var blocks []block
	for _, paragraph := range strings.Split(strings.TrimSpace(body), "\n\n") {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		if codePattern.MatchString(paragraph) {
			blocks = append(blocks, block{Code: paragraph})
			continue
		}

		var lines []line
		for _, text := range strings.Split(paragraph, "\n") {
			text = strings.TrimSpace(text)
			if linkPattern.MatchString(text) {
				lines = append(lines, line{Link: text})
			} else {
				lines = append(lines, line{Text: text})
			}
		}
		blocks = append(blocks, block{Lines: lines})
	}
	return blocks
}

// The layout is tables with inline styles, what every mail client draws
// alike; the type is the system's, as the sign-in pages fall back to.
var page = template.Must(template.New("email").Parse(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light">
<title>{{.Subject}}</title>
</head>
<body style="margin:0;padding:0;background:#ebedf0;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#ebedf0;">
<tr><td align="center" style="padding:32px 16px;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="max-width:480px;background:#ffffff;border-radius:12px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#000000;">
<tr><td style="padding:28px 32px 4px;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr>
{{- if .Brand.LogoURL}}<td style="padding-right:12px;vertical-align:middle;"><img src="{{.Brand.LogoURL}}" width="40" height="40" alt="" style="display:block;width:40px;height:40px;border:0;border-radius:8px;"></td>{{end -}}
{{- if .Brand.Name}}<td style="vertical-align:middle;font-size:17px;line-height:22px;font-weight:600;">{{.Brand.Name}}</td>{{end -}}
</tr></table>
</td></tr>
<tr><td style="padding:16px 32px 28px;font-size:15px;line-height:22px;">
{{- range .Blocks}}
{{- if .Code}}
<p style="margin:0 0 16px;"><span style="display:inline-block;padding:12px 20px;background:#f2f3f5;border-radius:8px;font-family:'SF Mono',Menlo,Consolas,monospace;font-size:28px;line-height:32px;font-weight:600;letter-spacing:6px;">{{.Code}}</span></p>
{{- else}}
<p style="margin:0 0 16px;">
{{- range $i, $line := .Lines}}{{if $i}}<br>{{end}}{{if $line.Link}}<a href="{{$line.Link}}" style="display:inline-block;margin-top:4px;padding:10px 18px;background:#2475d6;border-radius:8px;color:#ffffff;font-weight:500;text-decoration:none;word-break:break-all;">{{$line.Link}}</a>{{else}}{{$line.Text}}{{end}}{{end -}}
</p>
{{- end}}
{{- end}}
</td></tr>
</table>
{{- if .Brand.Name}}
<p style="margin:16px 0 0;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;font-size:12px;line-height:16px;color:#818c99;">{{.Brand.Name}}</p>
{{- end}}
</td></tr>
</table>
</body>
</html>
`))

// htmlOf is the message's text set as a page headed by the brand.
func htmlOf(brand Brand, msg Message) (string, error) {
	var out bytes.Buffer
	err := page.Execute(&out, struct {
		Subject string
		Brand   Brand
		Blocks  []block
	}{msg.Subject, brand, blocksOf(msg.Body)})
	return out.String(), err
}
