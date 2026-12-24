package site

import (
	"fmt"
	"strings"
)

type fontFace struct {
	family    string
	weight    int
	style     string
	prefix    string
	embedPath string
}

const (
	openMonoRange     = "U+0020-007E,U+00A0-017F,U+2000-206F,U+20AC,U+2122,U+2190-21FF,U+2212,U+2215,U+2248,U+2260,U+2264-2265,U+2500-257F,U+2713,U+2715,U+FFFD"
	preloadFontPrefix = "openmono-kinky-400"
)

// fontFaces lists the self-hosted OpenMono styles embedded in site CSS (SIL OFL 1.1).
var fontFaces = []fontFace{
	{family: "OpenMono Kinky", weight: 400, style: "normal", prefix: "openmono-kinky-400", embedPath: "assets/fonts/openmono-kinky-400.woff2"},
	{family: "OpenMono Kinky", weight: 400, style: "italic", prefix: "openmono-kinky-400i", embedPath: "assets/fonts/openmono-kinky-400i.woff2"},
	{family: "OpenMono Kinky", weight: 500, style: "normal", prefix: "openmono-500", embedPath: "assets/fonts/openmono-500.woff2"},
	{family: "OpenMono Kinky", weight: 700, style: "normal", prefix: "openmono-700", embedPath: "assets/fonts/openmono-700.woff2"},
	{family: "OpenMono Cond", weight: 500, style: "normal", prefix: "openmono-cond-500", embedPath: "assets/fonts/openmono-cond-500.woff2"},
}

const fallbackFontCSS = `@font-face{font-family:'OpenMono Kinky Fallback';src:local('Menlo'),local('Consolas'),local('DejaVu Sans Mono'),local('Courier New');size-adjust:99.66%;ascent-override:92%;descent-override:24%;line-gap-override:0%;}
@font-face{font-family:'OpenMono Cond Fallback';src:local('Menlo'),local('Consolas'),local('Courier New');size-adjust:87.2%;ascent-override:92%;descent-override:24%;line-gap-override:0%;}
`

func buildFontCSS(assetsDir string) (string, string, error) {
	var b strings.Builder
	var preloadHref string
	for _, f := range fontFaces {
		href, err := writeHashedAsset(f.embedPath, f.prefix, ".woff2", assetsDir)
		if err != nil {
			return "", "", err
		}
		if f.prefix == preloadFontPrefix {
			preloadHref = href
		}
		fmt.Fprintf(
			&b,
			"@font-face{font-family:'%s';font-style:%s;font-display:swap;font-weight:%d;src:url(%s) format('woff2');unicode-range:%s;}\n",
			f.family,
			f.style,
			f.weight,
			href,
			openMonoRange,
		)
	}
	b.WriteString(fallbackFontCSS)
	return b.String(), preloadHref, nil
}
