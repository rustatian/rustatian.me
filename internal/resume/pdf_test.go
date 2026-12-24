package resume

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/rustatian/rustatian.me/internal/profile"
)

func TestDefaultData(t *testing.T) {
	d := DefaultData()

	if d.Profile != profile.Profile {
		t.Errorf("Profile = %+v, want %+v", d.Profile, profile.Profile)
	}
	if len(d.Enterprise) != 5 {
		t.Errorf("len(Enterprise) = %d, want 5", len(d.Enterprise))
	}
	if len(d.OSS) != 2 {
		t.Fatalf("len(OSS) = %d, want 2", len(d.OSS))
	}
	if d.OSS[0].Org != "RoadRunner" || d.OSS[1].Org != "Rapira" {
		t.Errorf("OSS orgs = [%q, %q], want [RoadRunner, Rapira]", d.OSS[0].Org, d.OSS[1].Org)
	}
	if len(d.SkillGroups) != len(profile.SkillGroups) {
		t.Errorf("len(SkillGroups) = %d, want %d", len(d.SkillGroups), len(profile.SkillGroups))
	}
	if len(d.Certifications) != 2 {
		t.Errorf("len(Certifications) = %d, want 2", len(d.Certifications))
	}
}

func TestGeneratePDF(t *testing.T) {
	defaultBytes, err := GeneratePDF(DefaultData())
	if err != nil {
		t.Fatalf("GeneratePDF(DefaultData()) err = %v", err)
	}
	if !bytes.HasPrefix(defaultBytes, []byte("%PDF-")) {
		t.Fatalf("PDF missing %%PDF- header")
	}
	if !bytes.HasSuffix(bytes.TrimSpace(defaultBytes), []byte("%%EOF")) {
		t.Fatalf("PDF missing %%%%EOF trailer")
	}
	if !bytes.Contains(bytes.ToLower(defaultBytes), []byte("openmono")) {
		t.Errorf("PDF missing embedded OpenMono font marker")
	}
	if !bytes.Contains(defaultBytes, []byte("/ToUnicode")) {
		t.Errorf("PDF missing /ToUnicode cmap required for ATS text extraction")
	}

	gotURIs := extractLinkURIs(defaultBytes)
	wantURIs := []string{
		"mailto:piashchynski.valery@gmail.com",
		"https://github.com/rustatian",
		"https://www.linkedin.com/in/rustatian/",
		"https://rustatian.me",
		"https://roadrunner.dev",
		"https://github.com/roadrunner-server/roadrunner",
		"https://rapira.rs",
		"https://github.com/rapira-rs/rapira",
	}
	for _, uri := range wantURIs {
		if !slices.Contains(gotURIs, uri) {
			t.Errorf("PDF link annotations missing URI %q (got %v)", uri, gotURIs)
		}
	}

	pages := parsePageCount(t, defaultBytes)
	if pages != 2 {
		t.Errorf("PDF page count = %d, want 2", pages)
	}

	extractedPages := extractPDFPages(t, defaultBytes)
	if len(extractedPages) != 2 {
		t.Fatalf("extracted page count = %d, want 2", len(extractedPages))
	}
	fullText := joinPageText(extractedPages)
	for _, want := range []string{
		"Valery Piashchynski",
		"SUMMARY",
		"PRODUCTION EXPERIENCE",
		"OPEN SOURCE",
		"TECHNICAL SKILLS",
		"CERTIFICATIONS",
		"1,500-VM fleet",
		"12M+ Composer installs",
		"3kwbzdhw7e3n",
		"mvavpokftwcg",
		"AutoGen, CrewAI, LangChain",
	} {
		if !strings.Contains(fullText, want) {
			t.Errorf("extracted DefaultData PDF text missing %q", want)
		}
	}

	t.Run("deterministic across sequential and concurrent calls", func(t *testing.T) {
		second, err := GeneratePDF(DefaultData())
		if err != nil {
			t.Fatalf("second GeneratePDF err = %v", err)
		}
		if !bytes.Equal(defaultBytes, second) {
			t.Errorf("sequential GeneratePDF calls produced different bytes (%d vs %d)", len(defaultBytes), len(second))
		}

		const workers = 4
		results := make([][]byte, workers)
		errs := make([]error, workers)
		var wg sync.WaitGroup
		for i := range workers {
			wg.Go(func() {
				results[i], errs[i] = GeneratePDF(DefaultData())
			})
		}
		wg.Wait()

		for i := range workers {
			if errs[i] != nil {
				t.Fatalf("worker %d err = %v", i, errs[i])
			}
			if !bytes.Equal(defaultBytes, results[i]) {
				t.Errorf("worker %d produced different PDF bytes", i)
			}
		}
	})

	t.Run("minimal empty sections", func(t *testing.T) {
		out, err := GeneratePDF(Data{Profile: profile.Info{Name: "Minimal Engineer"}})
		if err != nil {
			t.Fatalf("GeneratePDF err = %v", err)
		}
		if n := parsePageCount(t, out); n != 1 {
			t.Errorf("page count = %d, want 1", n)
		}
		if got := joinPageText(extractPDFPages(t, out)); !strings.Contains(got, "Minimal Engineer") {
			t.Errorf("extracted text %q missing name", got)
		}
	})

	t.Run("Polish UTF-8 characters", func(t *testing.T) {
		const diacritics = "ą ć ę ł ń ó ś ź ż Ą Ć Ę Ł Ń Ó Ś Ź Ż"
		out, err := GeneratePDF(Data{
			Profile: profile.Info{
				Name:     "Valery Piashchynski",
				Location: "Wrocław, Poland",
				Email:    "piashchynski.valery@gmail.com",
				Bio:      "Diacritics check: " + diacritics,
			},
		})
		if err != nil {
			t.Fatalf("GeneratePDF err = %v", err)
		}
		text := joinPageText(extractPDFPages(t, out))
		if strings.ContainsRune(text, utf8.RuneError) {
			t.Errorf("extracted Polish PDF text contains replacement rune: %q", text)
		}
		if !strings.Contains(text, "Wrocław") {
			t.Errorf("extracted PDF text missing Wrocław: %q", text)
		}
		for _, r := range strings.Fields(diacritics) {
			if !strings.Contains(text, r) {
				t.Errorf("extracted PDF text missing Polish character %q: %q", r, text)
			}
		}
	})

	t.Run("long org and stack wrap to separate lines inside margins", func(t *testing.T) {
		out, err := GeneratePDF(Data{
			Profile: profile.Info{
				Name:     "Long Stack Test",
				Location: "Wrocław, Poland",
				Email:    "contact@corp.test",
				Bio:      "Summary line.",
			},
			Enterprise: []profile.TimelineEntry{
				{
					Date:  "01/2020 - Present",
					Role:  "Principal Systems Engineer With A Very Long Title That Must Wrap Cleanly Onto Multiple Lines",
					Org:   "Very Long Enterprise Organization Name With Multiple Subsidiaries",
					Stack: "Rust, Go, Python, Kubernetes, PostgreSQL, Redis, Kafka, Temporal, Prometheus, Grafana, Datadog, OpenTelemetry",
					Bullets: []string{
						"Built a high-throughput distributed orchestration engine across many regions.",
					},
				},
			},
			OSS: []profile.TimelineEntry{
				{
					Date:        "01/2021 - Present",
					Role:        "Creator and lead maintainer of a very long open source runtime name",
					Org:         "SuperLongOSSProject",
					Website:     "https://example.com",
					WebsiteText: "example.com",
					Href:        "https://github.com/example/very-long-repository-name",
					HrefText:    "github.com/example/very-long-repository-name",
					Stack:       "Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring, LLVM PGO, eBPF, perf, flamegraphs, mimalloc-sys, OpenTelemetry, Prometheus, Grafana",
					Bullets: []string{
						"Delivered measurable latency improvements across production workloads.",
					},
				},
			},
		})
		if err != nil {
			t.Fatalf("GeneratePDF err = %v", err)
		}
		pdfPages := extractPDFPages(t, out)
		if len(pdfPages) == 0 {
			t.Fatalf("no extracted pages")
		}
		for pi, pg := range pdfPages {
			for _, run := range pg.runs {
				if run.fontSize <= 0 {
					t.Errorf("page %d run %q missing fontSize", pi+1, run.text)
				}
				rightX := run.x + run.fontSize*0.6*float64(utf8.RuneCountInString(run.text))
				if run.x < marginX-1.0 || rightX > pageWidth-marginX+1.0 {
					t.Errorf("page %d run %q [x=%.2f, right=%.2f] outside margins [%.1f, %.1f]", pi+1, run.text, run.x, rightX, marginX, pageWidth-marginX)
				}
			}
		}

		p1 := pdfPages[0]
		titleY1 := findLineY(t, p1, "Principal Systems Engineer")
		titleY2 := findLineY(t, p1, "Lines")
		orgY := findLineY(t, p1, "Very Long Enterprise")
		stackY := findLineY(t, p1, "Kubernetes, PostgreSQL")
		entBulletY := findLineY(t, p1, "Built a high-throughput")
		if !(titleY1 > titleY2+5.0 && titleY2 > orgY+5.0 && orgY > stackY+5.0 && stackY > entBulletY+5.0) {
			t.Errorf("enterprise Y order invalid: title1=%.2f title2=%.2f org=%.2f stack=%.2f bullet=%.2f", titleY1, titleY2, orgY, stackY, entBulletY)
		}

		ossTitleY := findLineY(t, p1, "SuperLongOSSProject")
		ossLinkY := findLineY(t, p1, "example.com")
		ossRepoY := findLineY(t, p1, "github.com/example/very-long-repository-name")
		ossStackY1 := findLineY(t, p1, "Rust, tokio, hyper")
		ossStackY2 := findLineY(t, p1, "OpenTelemetry, Prometheus, Grafana")
		ossBulletY := findLineY(t, p1, "Delivered measurable latency")
		if math.Abs(ossLinkY-ossRepoY) >= 1.5 {
			t.Errorf("OSS links do not share sub-row Y: website=%.2f repo=%.2f", ossLinkY, ossRepoY)
		}
		if !(ossTitleY > ossLinkY+5.0 && ossLinkY > ossStackY1+5.0 && ossStackY1 > ossStackY2+5.0 && ossStackY2 > ossBulletY+5.0) {
			t.Errorf("OSS Y order invalid: title=%.2f link=%.2f stack1=%.2f stack2=%.2f bullet=%.2f", ossTitleY, ossLinkY, ossStackY1, ossStackY2, ossBulletY)
		}
	})

	t.Run("long header wraps without orphaned trailing separator", func(t *testing.T) {
		out, err := GeneratePDF(Data{
			Profile: profile.Info{
				Name:     "Long Contact Header Test",
				Handle:   "rustatian",
				Location: "Very Long Metropolitan Area Name In Lower Silesia, Poland, European Union",
				Email:    "very.long.email.address.for.wrapping.verification@example-domain.org",
			},
		})
		if err != nil {
			t.Fatalf("GeneratePDF err = %v", err)
		}
		pdfPages := extractPDFPages(t, out)
		if len(pdfPages) == 0 {
			t.Fatalf("no extracted pages")
		}
		lines := groupLines(pdfPages[0].runs)
		if len(lines) < 3 {
			t.Fatalf("expected wrapped contact header across >=3 lines, got %v", lines)
		}
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasSuffix(trimmed, "|") || strings.HasPrefix(trimmed, "|") {
				t.Errorf("header line has orphaned separator: %q", line)
			}
		}
	})

	t.Run("synthetic multi-page overflow spans 3+ pages", func(t *testing.T) {
		var ent []profile.TimelineEntry
		for i := range 24 {
			bullets := []string{
				fmt.Sprintf("Entry %02d delivered resilient production services across clusters.", i+1),
				fmt.Sprintf("Entry %02d reduced tail latency under sustained load with profiling.", i+1),
			}
			if i == 9 {
				for b := range 10 {
					bullets = append(bullets, fmt.Sprintf("Long entry extra bullet %02d verifying pagination across multiple pages.", b+1))
				}
			}
			ent = append(ent, profile.TimelineEntry{
				Kind:     profile.KindEnterprise,
				Date:     fmt.Sprintf("01/%04d - 12/%04d", 2000+i, 2001+i),
				Role:     fmt.Sprintf("Role Number %02d", i+1),
				Org:      fmt.Sprintf("Organization %02d", i+1),
				Location: "Remote",
				Stack:    "Go, Rust, Python, PostgreSQL",
				Bullets:  bullets,
			})
		}
		out, err := GeneratePDF(Data{
			Profile:    profile.Info{Name: "Multi Page Overflow", Bio: "Overflow test summary."},
			Enterprise: ent,
		})
		if err != nil {
			t.Fatalf("GeneratePDF err = %v", err)
		}
		count := parsePageCount(t, out)
		if count < 3 {
			t.Errorf("overflow page count = %d, want >= 3", count)
		}
		pdfPages := extractPDFPages(t, out)
		if len(pdfPages) != count {
			t.Fatalf("extracted page count = %d, want %d", len(pdfPages), count)
		}
		pageTexts := make([]string, len(pdfPages))
		for i := range pdfPages {
			pageTexts[i] = joinPageText(pdfPages[i : i+1])
		}
		fullText := strings.Join(pageTexts, "\n")
		for i := range 24 {
			wantRole := fmt.Sprintf("Role Number %02d", i+1)
			if !strings.Contains(fullText, wantRole) {
				t.Errorf("overflow PDF missing %q", wantRole)
			}
		}
		// Role Number 10 would run from 612.6 pt to 784.2 pt (> 760.0 pt limit), so ensureSpace must move it intact to page 2.
		entry10Page := -1
		for i, pt := range pageTexts {
			if strings.Contains(pt, "Role Number 10") {
				if entry10Page != -1 {
					t.Fatalf("Role Number 10 appeared on multiple pages (%d and %d)", entry10Page+1, i+1)
				}
				entry10Page = i
			}
		}
		if entry10Page != 1 {
			t.Fatalf("Role Number 10 page = %d, want page 2 (0-indexed 1)", entry10Page+1)
		}
		for b := range 10 {
			wantBullet := fmt.Sprintf("Long entry extra bullet %02d", b+1)
			for i, pt := range pageTexts {
				has := strings.Contains(pt, wantBullet)
				if i == entry10Page && !has {
					t.Errorf("page %d missing %q (must stay intact with Role Number 10)", entry10Page+1, wantBullet)
				}
				if i != entry10Page && has {
					t.Errorf("bullet %q split onto page %d instead of page %d", wantBullet, i+1, entry10Page+1)
				}
			}
		}
		if !strings.Contains(pageTexts[0], "Role Number 01") {
			t.Errorf("page 1 missing first entry")
		}
		if !strings.Contains(pageTexts[len(pageTexts)-1], "Role Number 24") {
			t.Errorf("last page missing last entry")
		}
	})
}

var (
	pageCountRe = regexp.MustCompile(`/Type\s*/Pages\b[^>]*?/Count\s+(\d+)`)
	objRe       = regexp.MustCompile(`(?s)(\d+)\s+0\s+obj\b(.*?)endobj`)
	streamRe    = regexp.MustCompile(`(?s)<<(.*?)>>\s*stream\r?\n(.*?)\r?\nendstream`)
	linkURIRe   = regexp.MustCompile(`/URI\s*\(((?:\\.|[^\\)])*)\)`)
	kidsRe      = regexp.MustCompile(`/Kids\s*\[([^\]]*)\]`)
	refRe       = regexp.MustCompile(`(\d+)\s+0\s+R`)
	contentsRe  = regexp.MustCompile(`/Contents\s+(?:\[([^\]]*)\]|(\d+)\s+0\s+R)`)
	resRefRe    = regexp.MustCompile(`/Resources\s+(\d+)\s+0\s+R`)
	fontMapRe   = regexp.MustCompile(`/(F[0-9A-Za-z]+)\s+(\d+)\s+0\s+R`)
	toUniRefRe  = regexp.MustCompile(`/ToUnicode\s+(\d+)\s+0\s+R`)
	bfCharRe    = regexp.MustCompile(`(?s)beginbfchar(.*?)endbfchar`)
	bfCharPair  = regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>`)
	bfRangeRe   = regexp.MustCompile(`(?s)beginbfrange(.*?)endbfrange`)
	bfRangeLine = regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>`)
)

type textRun struct {
	x        float64
	y        float64
	fontSize float64
	text     string
}

type pdfPage struct {
	runs []textRun
}

func parsePageCount(t *testing.T, pdf []byte) int {
	t.Helper()
	m := pageCountRe.FindSubmatch(pdf)
	if len(m) < 2 {
		t.Fatalf("could not locate /Type /Pages /Count in generated PDF")
	}
	n, err := strconv.Atoi(string(m[1]))
	if err != nil {
		t.Fatalf("parse page count %q: %v", m[1], err)
	}
	return n
}

func extractLinkURIs(pdf []byte) []string {
	var uris []string
	for _, m := range objRe.FindAllSubmatch(pdf, -1) {
		body := m[2]
		if !bytes.Contains(body, []byte("/Subtype /Link")) && !bytes.Contains(body, []byte("/Subtype/Link")) {
			continue
		}
		for _, um := range linkURIRe.FindAllSubmatch(body, -1) {
			uris = append(uris, string(unescapePDFLiteral(um[1])))
		}
	}
	return uris
}

func extractPDFPages(t *testing.T, pdf []byte) []pdfPage {
	t.Helper()
	objs := make(map[int][]byte)
	for _, m := range objRe.FindAllSubmatch(pdf, -1) {
		id, err := strconv.Atoi(string(m[1]))
		if err != nil {
			t.Fatalf("parse object id %q: %v", m[1], err)
		}
		objs[id] = m[2]
	}

	var pageIDs []int
	for _, body := range objs {
		if !bytes.Contains(body, []byte("/Type /Pages")) && !bytes.Contains(body, []byte("/Type/Pages")) {
			continue
		}
		km := kidsRe.FindSubmatch(body)
		if len(km) < 2 {
			continue
		}
		for _, rm := range refRe.FindAllSubmatch(km[1], -1) {
			id, err := strconv.Atoi(string(rm[1]))
			if err == nil {
				pageIDs = append(pageIDs, id)
			}
		}
		break
	}
	if len(pageIDs) == 0 {
		t.Fatalf("no /Kids pages found in PDF")
	}

	cmaps := make(map[int]map[uint16]rune)
	getFontCMap := func(fontObjID int) map[uint16]rune {
		if cm, ok := cmaps[fontObjID]; ok {
			return cm
		}
		cm := make(map[uint16]rune)
		fbody := objs[fontObjID]
		if tm := toUniRefRe.FindSubmatch(fbody); len(tm) == 2 {
			tid, _ := strconv.Atoi(string(tm[1]))
			raw := decodePDFStream(t, objs[tid])
			parseToUnicode(raw, cm)
		}
		cmaps[fontObjID] = cm
		return cm
	}

	pages := make([]pdfPage, 0, len(pageIDs))
	for _, pid := range pageIDs {
		pbody := objs[pid]
		resBody := pbody
		if rm := resRefRe.FindSubmatch(pbody); len(rm) == 2 {
			rid, _ := strconv.Atoi(string(rm[1]))
			if rb, ok := objs[rid]; ok {
				resBody = rb
			}
		}
		fontMaps := make(map[string]map[uint16]rune)
		for _, fm := range fontMapRe.FindAllSubmatch(resBody, -1) {
			fname := string(fm[1])
			fid, _ := strconv.Atoi(string(fm[2]))
			cm := getFontCMap(fid)
			if len(cm) == 0 {
				t.Fatalf("font %s (obj %d) has empty /ToUnicode CMap", fname, fid)
			}
			fontMaps[fname] = cm
		}
		if len(fontMaps) == 0 {
			t.Fatalf("page obj %d has no resolved font /ToUnicode maps", pid)
		}

		cm := contentsRe.FindSubmatch(pbody)
		if len(cm) < 3 {
			continue
		}
		var streamBuf bytes.Buffer
		if len(cm[2]) > 0 {
			cid, _ := strconv.Atoi(string(cm[2]))
			streamBuf.Write(decodePDFStream(t, objs[cid]))
		} else {
			for _, rm := range refRe.FindAllSubmatch(cm[1], -1) {
				cid, _ := strconv.Atoi(string(rm[1]))
				streamBuf.Write(decodePDFStream(t, objs[cid]))
				streamBuf.WriteByte('\n')
			}
		}

		pages = append(pages, pdfPage{runs: parseContentRuns(streamBuf.Bytes(), fontMaps)})
	}
	return pages
}

func decodePDFStream(t *testing.T, objBody []byte) []byte {
	t.Helper()
	sm := streamRe.FindSubmatch(objBody)
	if len(sm) < 3 {
		return nil
	}
	dict, data := sm[1], sm[2]
	if !bytes.Contains(dict, []byte("/FlateDecode")) {
		return data
	}
	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("zlib.NewReader: %v", err)
	}
	defer func() { _ = zr.Close() }()
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("zlib ReadAll: %v", err)
	}
	return out
}

func parseToUnicode(cmap []byte, dst map[uint16]rune) {
	for _, blk := range bfCharRe.FindAllSubmatch(cmap, -1) {
		for _, m := range bfCharPair.FindAllSubmatch(blk[1], -1) {
			src, err1 := strconv.ParseUint(string(m[1]), 16, 16)
			val, err2 := strconv.ParseUint(string(m[2]), 16, 32)
			if err1 == nil && err2 == nil {
				dst[uint16(src)] = rune(val)
			}
		}
	}
	for _, blk := range bfRangeRe.FindAllSubmatch(cmap, -1) {
		for _, m := range bfRangeLine.FindAllSubmatch(blk[1], -1) {
			start, err1 := strconv.ParseUint(string(m[1]), 16, 16)
			end, err2 := strconv.ParseUint(string(m[2]), 16, 16)
			base, err3 := strconv.ParseUint(string(m[3]), 16, 32)
			if err1 != nil || err2 != nil || err3 != nil {
				continue
			}
			for g := start; g <= end; g++ {
				dst[uint16(g)] = rune(base + (g - start))
			}
		}
	}
}

func parseContentRuns(stream []byte, fontMaps map[string]map[uint16]rune) []textRun {
	var runs []textRun
	var curFont map[uint16]rune
	var curSize float64
	var curX, curY float64
	var stack []string
	var strStack [][]byte

	i := 0
	for i < len(stream) {
		ch := stream[i]
		if ch <= ' ' {
			i++
			continue
		}
		if ch == '(' {
			val, next := readPDFLiteral(stream, i+1)
			strStack = append(strStack, val)
			i = next
			continue
		}
		if ch == '<' && i+1 < len(stream) && stream[i+1] != '<' {
			end := bytes.IndexByte(stream[i+1:], '>')
			if end < 0 {
				break
			}
			hexStr := strings.ReplaceAll(string(stream[i+1:i+1+end]), " ", "")
			val, err := hex.DecodeString(hexStr)
			if err == nil {
				strStack = append(strStack, val)
			}
			i = i + 2 + end
			continue
		}
		if ch == '/' {
			start := i
			i++
			for i < len(stream) && stream[i] > ' ' && !bytes.ContainsRune([]byte("()<>[]{}/%"), rune(stream[i])) {
				i++
			}
			stack = append(stack, string(stream[start:i]))
			continue
		}
		if ch == '[' || ch == ']' {
			i++
			continue
		}
		start := i
		for i < len(stream) && stream[i] > ' ' && !bytes.ContainsRune([]byte("()<>[]{}/%"), rune(stream[i])) {
			i++
		}
		tok := string(stream[start:i])
		switch tok {
		case "BT":
			curX, curY = 0, 0
			stack = stack[:0]
			strStack = strStack[:0]
		case "Tf":
			if len(stack) >= 2 {
				fname := strings.TrimPrefix(stack[len(stack)-2], "/")
				curFont = fontMaps[fname]
				curSize, _ = strconv.ParseFloat(stack[len(stack)-1], 64)
			}
			stack = stack[:0]
		case "Tm":
			if len(stack) >= 6 {
				curX, _ = strconv.ParseFloat(stack[len(stack)-2], 64)
				curY, _ = strconv.ParseFloat(stack[len(stack)-1], 64)
			}
			stack = stack[:0]
		case "Td", "TD":
			if len(stack) >= 2 {
				dx, _ := strconv.ParseFloat(stack[len(stack)-2], 64)
				dy, _ := strconv.ParseFloat(stack[len(stack)-1], 64)
				curX += dx
				curY += dy
			}
			stack = stack[:0]
		case "Tj":
			if len(strStack) > 0 {
				text := decodeGlyphBytes(strStack[len(strStack)-1], curFont)
				if text != "" {
					runs = append(runs, textRun{x: curX, y: curY, fontSize: curSize, text: text})
				}
			}
			strStack = strStack[:0]
			stack = stack[:0]
		case "TJ":
			var b strings.Builder
			for _, raw := range strStack {
				b.WriteString(decodeGlyphBytes(raw, curFont))
			}
			if b.Len() > 0 {
				runs = append(runs, textRun{x: curX, y: curY, fontSize: curSize, text: b.String()})
			}
			strStack = strStack[:0]
			stack = stack[:0]
		case "ET", "re", "f", "S", "s", "W", "n", "q", "Q", "cm", "w", "J", "j", "d", "rg", "RG", "g", "G", "m", "l", "h", "B":
			stack = stack[:0]
			strStack = strStack[:0]
		default:
			stack = append(stack, tok)
		}
	}
	return runs
}

func readPDFLiteral(src []byte, start int) ([]byte, int) {
	var out []byte
	depth := 1
	i := start
	for i < len(src) && depth > 0 {
		ch := src[i]
		if ch == '\\' && i+1 < len(src) {
			out = append(out, '\\', src[i+1])
			i += 2
			continue
		}
		if ch == '(' {
			depth++
			out = append(out, ch)
			i++
			continue
		}
		if ch == ')' {
			depth--
			if depth > 0 {
				out = append(out, ch)
			}
			i++
			continue
		}
		out = append(out, ch)
		i++
	}
	return unescapePDFLiteral(out), i
}

func unescapePDFLiteral(raw []byte) []byte {
	var out []byte
	for i := 0; i < len(raw); i++ {
		if raw[i] != '\\' || i+1 >= len(raw) {
			out = append(out, raw[i])
			continue
		}
		i++
		switch raw[i] {
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case '(', ')', '\\':
			out = append(out, raw[i])
		default:
			if raw[i] >= '0' && raw[i] <= '7' {
				end := min(i+3, len(raw))
				oct := string(raw[i : i+1])
				for j := i + 1; j < end && raw[j] >= '0' && raw[j] <= '7'; j++ {
					oct += string(raw[j])
					i = j
				}
				v, err := strconv.ParseUint(oct, 8, 8)
				if err == nil {
					out = append(out, byte(v))
				}
			} else {
				out = append(out, raw[i])
			}
		}
	}
	return out
}

func decodeGlyphBytes(raw []byte, cmap map[uint16]rune) string {
	if len(cmap) == 0 {
		return string(raw)
	}
	var b strings.Builder
	for i := 0; i+1 < len(raw); i += 2 {
		gid := uint16(raw[i])<<8 | uint16(raw[i+1])
		if r, ok := cmap[gid]; ok {
			b.WriteRune(r)
		} else {
			b.WriteRune(utf8.RuneError)
		}
	}
	return b.String()
}

func groupLines(runs []textRun) []string {
	type line struct {
		y     float64
		parts []string
	}
	var lines []line
	for _, run := range runs {
		placed := false
		for i := range lines {
			if math.Abs(lines[i].y-run.y) < 1.5 {
				lines[i].parts = append(lines[i].parts, run.text)
				placed = true
				break
			}
		}
		if !placed {
			lines = append(lines, line{y: run.y, parts: []string{run.text}})
		}
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = strings.Join(l.parts, "")
	}
	return out
}

func joinPageText(pages []pdfPage) string {
	var b strings.Builder
	for _, pg := range pages {
		for _, line := range groupLines(pg.runs) {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func findLineY(t *testing.T, pg pdfPage, substr string) float64 {
	t.Helper()
	for _, run := range pg.runs {
		if strings.Contains(run.text, substr) {
			return run.y
		}
	}
	t.Fatalf("line containing %q not found in page runs (%d runs)", substr, len(pg.runs))
	return 0
}
