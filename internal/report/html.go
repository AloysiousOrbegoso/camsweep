package report

import (
	"fmt"
	"html/template"
	"io"

	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

// WriteHTML writes one self-contained page from a network scan, a Wi-Fi scan or
// both; either may be nil. The page loads nothing: names and page titles come
// from devices and neighbors, so everything is escaped and no script can run.
func WriteHTML(w io.Writer, r *Result, nearby *wifi.Result) error {
	if err := htmlTemplate.Execute(w, NewView(r, nearby)); err != nil {
		return fmt.Errorf("writing HTML report: %w", err)
	}
	return nil
}

var htmlTemplate = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>CamSweep report</title>
<style>
:root { color-scheme: light dark; }
body { font: 16px/1.5 system-ui, sans-serif; max-width: 48rem; margin: 2rem auto; padding: 0 1rem; }
section.item { border: 1px solid #8888; border-radius: 8px; padding: .25rem 1rem .75rem; margin: 1rem 0; overflow-wrap: anywhere; }
h3 { font-size: 1rem; }
dt { font-weight: 600; }
dd { margin: 0 0 .25rem 1rem; }
.notice { border-left: 4px solid #b45309; padding-left: 1rem; }
</style>
</head>
<body>
<h1>CamSweep report</h1>
<p>CamSweep helps you look. It cannot guarantee that there is, or is not, a camera.</p>
{{with .Network}}
<h2>Network devices</h2>
<p>Scanned {{.When}}: {{.Ranges}} ({{.Addresses}} addresses) from {{.Address}} on {{.Interface}}.</p>
{{with .Notice}}<p class="notice"><strong>Important:</strong> {{.}}</p>{{end}}
{{range .Summary}}<p>{{.}}</p>{{end}}
{{range .Devices}}<section class="item">
<h3>{{.Title}}</h3>
{{if .Band}}<p><strong>{{.Band}}</strong> (score {{.Score}} of 100)</p>
{{with .Reasons}}<ul>{{range .}}<li>{{printf "%+d" .Points}}: {{.Text}}</li>{{end}}</ul>{{end}}{{end}}
{{with .Facts}}<dl>{{range .}}<dt>{{.Label}}</dt><dd>{{.Text}}</dd>{{end}}</dl>{{end}}
</section>{{end}}
{{range .Notes}}<p>Note: {{.}}</p>{{end}}
{{end}}
{{with .Wifi}}
<h2>Nearby Wi-Fi networks</h2>
<p>Listed {{.When}}.</p>
{{range .Notices}}<p class="notice">{{.}}</p>{{end}}
<p>{{.Summary}}</p>
{{range .Networks}}<section class="item">
<h3>{{.Name}}</h3>
<p>{{.Facts}}</p>
{{with .Flags}}<ul>{{range .}}<li>{{.}}</li>{{end}}</ul>{{end}}
</section>{{end}}
{{end}}
</body>
</html>
`))
