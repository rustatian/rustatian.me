// Package resume generates a deterministic, single-column ATS PDF resume from profile data.
package resume

import (
	"bytes"
	_ "embed"
	"fmt"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"

	"github.com/rustatian/rustatian.me/internal/profile"
)

//go:embed fonts/OpenMono-Regular.ttf
var regularTTF []byte

//go:embed fonts/OpenMono-Bold.ttf
var boldTTF []byte

const (
	fontFamily   = "OpenMono"
	marginX      = 36.0
	marginY      = 32.0
	pageWidth    = 612.0 // US Letter width in pt
	pageHeight   = 792.0 // US Letter height in pt
	contentWidth = pageWidth - 2*marginX
)

var fixedTimestamp = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

type rgb struct{ r, g, b int }

var (
	colorStrong = rgb{20, 19, 17}    // #141311
	colorBody   = rgb{38, 37, 31}    // #26251f
	colorSoft   = rgb{61, 58, 52}    // #3d3a34
	colorMuted  = rgb{92, 88, 80}    // #5c5850
	colorRule   = rgb{207, 205, 198} // #cfcdc6
	colorLink   = rgb{168, 66, 26}   // #a8421a
)

// Data holds the resume sections rendered into the PDF output.
type Data struct {
	Profile        profile.Info
	Enterprise     []profile.TimelineEntry
	OSS            []profile.TimelineEntry
	SkillGroups    []profile.SkillGroup
	Certifications []profile.Certification
}

// DefaultData builds printable resume data from internal/profile.
func DefaultData() Data {
	ent, oss := profile.SplitTimeline(profile.Timeline)
	return Data{
		Profile:        profile.Profile,
		Enterprise:     ent,
		OSS:            oss,
		SkillGroups:    profile.SkillGroups,
		Certifications: profile.Certifications,
	}
}

type contactSegment struct {
	label string
	url   string
}

type renderer struct {
	pdf *fpdf.Fpdf
}

// GeneratePDF renders data into a deterministic UTF-8 PDF document with clickable links.
func GeneratePDF(data Data) ([]byte, error) {
	pdf := fpdf.New("P", "pt", "Letter", "")
	pdf.SetMargins(marginX, marginY, marginX)
	pdf.SetAutoPageBreak(true, marginY)
	pdf.SetCatalogSort(true)
	pdf.SetCreationDate(fixedTimestamp)
	pdf.SetModificationDate(fixedTimestamp)
	pdf.SetTitle(data.Profile.Name+" - Resume", true)
	pdf.SetAuthor(data.Profile.Name, true)
	pdf.SetSubject("Software engineering resume", true)
	pdf.SetCreator("rustatian.me", true)

	// Clone embedded font slices because fpdf may mutate input slices across calls.
	pdf.AddUTF8FontFromBytes(fontFamily, "", bytes.Clone(regularTTF))
	pdf.AddUTF8FontFromBytes(fontFamily, "B", bytes.Clone(boldTTF))
	if pdf.Err() {
		return nil, fmt.Errorf("register fonts: %w", pdf.Error())
	}

	pdf.AddPage()
	r := &renderer{pdf: pdf}
	r.drawHeader(data.Profile)

	if strings.TrimSpace(data.Profile.Bio) != "" {
		r.drawSummary(data.Profile.Bio)
	}
	if len(data.Enterprise) > 0 {
		r.drawTimelineSection("PRODUCTION EXPERIENCE", data.Enterprise, false)
	}
	if len(data.OSS) > 0 {
		r.drawTimelineSection("OPEN SOURCE", data.OSS, true)
	}
	if len(data.SkillGroups) > 0 {
		r.drawSkills(data.SkillGroups)
	}
	if len(data.Certifications) > 0 {
		r.drawCertifications(data.Certifications)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("output pdf: %w", err)
	}
	return buf.Bytes(), nil
}

func (r *renderer) setText(c rgb) {
	r.pdf.SetTextColor(c.r, c.g, c.b)
}

func (r *renderer) setDraw(c rgb) {
	r.pdf.SetDrawColor(c.r, c.g, c.b)
}

func (r *renderer) ensureSpace(needed float64) {
	if r.pdf.GetY() > marginY && r.pdf.GetY()+needed > pageHeight-marginY {
		r.pdf.AddPage()
	}
}

func (r *renderer) drawRule(width float64) {
	y := r.pdf.GetY()
	r.setDraw(colorRule)
	r.pdf.SetLineWidth(width)
	r.pdf.Line(marginX, y, pageWidth-marginX, y)
}

func (r *renderer) drawHeader(info profile.Info) {
	r.pdf.SetFont(fontFamily, "B", 14.5)
	r.setText(colorStrong)
	r.pdf.CellFormat(contentWidth, 19, info.Name, "", 1, "L", false, 0, "")

	segments := buildContactSegments(info)
	if len(segments) > 0 {
		r.pdf.Ln(2)
		r.pdf.SetFont(fontFamily, "", 7.2)
		sep := " | "
		sepW := r.pdf.GetStringWidth(sep)
		for i, seg := range segments {
			segW := r.pdf.GetStringWidth(seg.label)
			needW := segW
			if i > 0 {
				needW += sepW
			}
			if r.pdf.GetX() > marginX && r.pdf.GetX()+needW > pageWidth-marginX {
				r.pdf.Ln(11.5)
				r.pdf.SetX(marginX)
			} else if i > 0 {
				r.setText(colorMuted)
				r.pdf.CellFormat(sepW, 11, sep, "", 0, "L", false, 0, "")
			}
			if seg.url != "" {
				r.setText(colorLink)
			} else {
				r.setText(colorSoft)
			}
			r.pdf.CellFormat(segW, 11, seg.label, "", 0, "L", false, 0, seg.url)
		}
		r.pdf.Ln(14)
	} else {
		r.pdf.Ln(4)
	}

	r.drawRule(0.6)
	r.pdf.Ln(9)
}

func buildContactSegments(info profile.Info) []contactSegment {
	var segs []contactSegment
	if info.Location != "" {
		segs = append(segs, contactSegment{label: info.Location})
	}
	if info.Email != "" {
		segs = append(segs, contactSegment{label: info.Email, url: "mailto:" + info.Email})
	}
	if info.Handle != "" {
		segs = append(segs,
			contactSegment{label: "github.com/rustatian", url: profile.GitHubURL},
			contactSegment{label: "linkedin.com/in/rustatian", url: profile.LinkedInURL},
			contactSegment{label: "rustatian.me", url: profile.SiteURL},
		)
	}
	return segs
}

func (r *renderer) drawSectionHeading(title string) {
	r.pdf.SetFont(fontFamily, "B", 8.2)
	r.setText(colorStrong)
	r.pdf.CellFormat(contentWidth, 12, title, "", 1, "L", false, 0, "")
	r.pdf.Ln(1.5)
	r.drawRule(0.5)
	r.pdf.Ln(5.5)
}

func (r *renderer) drawSummary(bio string) {
	r.pdf.SetFont(fontFamily, "", 7.8)
	lines := r.pdf.SplitText(bio, contentWidth)
	r.ensureSpace(20 + float64(len(lines))*11.2)
	r.drawSectionHeading("SUMMARY")
	// Restore regular weight after drawSectionHeading switches the font to bold.
	r.pdf.SetFont(fontFamily, "", 7.8)
	r.setText(colorBody)
	r.pdf.MultiCell(contentWidth, 11.2, bio, "", "L", false)
	r.pdf.Ln(8)
}

type entryLayout struct {
	dateW      float64
	titleMaxW  float64
	titleLines []string
	leftText   string
	leftW      float64
	isOSSLinks bool
	stackW     float64
	wrapStack  bool
	minHeight  float64
}

func (r *renderer) drawTimelineSection(title string, entries []profile.TimelineEntry, isOSS bool) {
	var firstLayout entryLayout
	firstHeight := 0.0
	if len(entries) > 0 {
		firstLayout = r.prepareEntryLayout(&entries[0], isOSS)
		firstHeight = firstLayout.minHeight
	}
	r.ensureSpace(22 + firstHeight)
	r.drawSectionHeading(title)

	for i := range entries {
		var layout entryLayout
		if i == 0 {
			layout = firstLayout
		} else {
			layout = r.prepareEntryLayout(&entries[i], isOSS)
		}
		r.ensureSpace(layout.minHeight)
		r.drawEntry(&entries[i], &layout)
		if i < len(entries)-1 {
			r.pdf.Ln(6)
		}
	}
	r.pdf.Ln(8)
}

func (r *renderer) prepareEntryLayout(entry *profile.TimelineEntry, isOSS bool) entryLayout {
	// Keep each entry intact on one page: wrapped title lines + sub-row + wrapped stack + all bullets.
	heading := entry.Role
	if isOSS && entry.Org != "" {
		heading = entry.Org + " - " + entry.Role
	}
	r.pdf.SetFont(fontFamily, "", 7.4)
	dateW := r.pdf.GetStringWidth(entry.Date)
	r.pdf.SetFont(fontFamily, "B", 8.4)
	titleMaxW := max(120.0, contentWidth-dateW-12)
	titleLines := r.pdf.SplitText(heading, titleMaxW)

	leftText := entryLeftText(entry, isOSS)
	isOSSLinks := isOSS && (entry.WebsiteText != "" || entry.HrefText != "")
	leftStyle := "B"
	if isOSSLinks {
		leftStyle = ""
	}
	r.pdf.SetFont(fontFamily, leftStyle, 7.4)
	leftW := r.pdf.GetStringWidth(leftText)

	r.pdf.SetFont(fontFamily, "", 7.0)
	stackW := r.pdf.GetStringWidth(entry.Stack)
	wrapStack := entry.Stack != "" && leftW+stackW+12 > contentWidth

	h := float64(max(1, len(titleLines)))*11.5 + 10.5 + 2.0
	if wrapStack {
		stackLines := max(1, len(r.pdf.SplitText(entry.Stack, contentWidth)))
		h += float64(stackLines) * 9.8
	}
	r.pdf.SetFont(fontFamily, "", 7.7)
	for _, bullet := range entry.Bullets {
		lines := r.pdf.SplitText(bullet, contentWidth-14)
		h += float64(max(1, len(lines)))*10.8 + 1.5
	}

	return entryLayout{
		dateW:      dateW,
		titleMaxW:  titleMaxW,
		titleLines: titleLines,
		leftText:   leftText,
		leftW:      leftW,
		isOSSLinks: isOSSLinks,
		stackW:     stackW,
		wrapStack:  wrapStack,
		minHeight:  h,
	}
}

func entryLeftText(entry *profile.TimelineEntry, isOSS bool) string {
	if !isOSS {
		if entry.Location != "" {
			return entry.Org + " · " + entry.Location
		}
		return entry.Org
	}
	var parts []string
	if entry.WebsiteText != "" {
		parts = append(parts, entry.WebsiteText)
	}
	if entry.HrefText != "" {
		parts = append(parts, entry.HrefText)
	}
	if len(parts) == 0 {
		return entry.Org
	}
	return strings.Join(parts, " · ")
}

func (r *renderer) drawEntry(entry *profile.TimelineEntry, layout *entryLayout) {
	r.pdf.SetFont(fontFamily, "B", 8.4)
	startY := r.pdf.GetY()

	r.setText(colorStrong)
	if len(layout.titleLines) > 0 {
		r.pdf.CellFormat(layout.titleMaxW, 11.5, layout.titleLines[0], "", 0, "L", false, 0, "")
	} else {
		r.pdf.CellFormat(layout.titleMaxW, 11.5, "", "", 0, "L", false, 0, "")
	}

	r.pdf.SetXY(marginX+contentWidth-layout.dateW, startY)
	r.pdf.SetFont(fontFamily, "", 7.4)
	r.setText(colorMuted)
	r.pdf.CellFormat(layout.dateW, 11.5, entry.Date, "", 1, "R", false, 0, "")

	if len(layout.titleLines) > 1 {
		r.pdf.SetFont(fontFamily, "B", 8.4)
		r.setText(colorStrong)
		for _, line := range layout.titleLines[1:] {
			r.pdf.CellFormat(contentWidth, 11.5, line, "", 1, "L", false, 0, "")
		}
	}

	r.drawSubRow(entry, layout)
	r.pdf.Ln(2)

	for _, bullet := range entry.Bullets {
		r.drawBullet(bullet)
	}
}

func (r *renderer) drawSubRow(entry *profile.TimelineEntry, layout *entryLayout) {
	rowY := r.pdf.GetY()

	if layout.isOSSLinks {
		r.pdf.SetFont(fontFamily, "", 7.4)
		r.pdf.SetXY(marginX, rowY)
		wrote := false
		if entry.WebsiteText != "" {
			w := r.pdf.GetStringWidth(entry.WebsiteText)
			r.setText(colorLink)
			r.pdf.CellFormat(w, 10.5, entry.WebsiteText, "", 0, "L", false, 0, entry.Website)
			wrote = true
		}
		if entry.HrefText != "" {
			if wrote {
				sep := " · "
				r.setText(colorMuted)
				r.pdf.CellFormat(r.pdf.GetStringWidth(sep), 10.5, sep, "", 0, "L", false, 0, "")
			}
			w := r.pdf.GetStringWidth(entry.HrefText)
			r.setText(colorLink)
			r.pdf.CellFormat(w, 10.5, entry.HrefText, "", 0, "L", false, 0, entry.Href)
		}
	} else {
		r.pdf.SetFont(fontFamily, "B", 7.4)
		r.setText(colorSoft)
		r.pdf.CellFormat(min(layout.leftW, contentWidth), 10.5, layout.leftText, "", 0, "L", false, 0, "")
	}

	if entry.Stack == "" {
		r.pdf.Ln(10.5)
		return
	}

	r.pdf.SetFont(fontFamily, "", 7.0)
	r.setText(colorMuted)
	if layout.wrapStack {
		r.pdf.Ln(10.5)
		r.pdf.MultiCell(contentWidth, 9.8, entry.Stack, "", "L", false)
		return
	}
	r.pdf.SetXY(marginX+contentWidth-layout.stackW, rowY)
	r.pdf.CellFormat(layout.stackW, 10.5, entry.Stack, "", 1, "R", false, 0, "")
}

func (r *renderer) drawBullet(text string) {
	r.pdf.SetFont(fontFamily, "", 7.7)
	lines := r.pdf.SplitText(text, contentWidth-14)
	r.ensureSpace(float64(max(1, len(lines))) * 10.8)

	y := r.pdf.GetY()
	r.setText(colorMuted)
	r.pdf.SetXY(marginX+4, y)
	r.pdf.CellFormat(8, 10.8, "•", "", 0, "L", false, 0, "")

	r.setText(colorBody)
	r.pdf.SetXY(marginX+14, y)
	r.pdf.MultiCell(contentWidth-14, 10.8, text, "", "L", false)
	r.pdf.Ln(1.5)
}

func (r *renderer) drawSkills(groups []profile.SkillGroup) {
	minH := 22.0 + 13.0
	r.ensureSpace(minH)
	r.drawSectionHeading("TECHNICAL SKILLS")

	for _, g := range groups {
		r.ensureSpace(13)
		r.pdf.SetX(marginX)
		r.pdf.SetFont(fontFamily, "B", 7.6)
		r.setText(colorStrong)
		r.pdf.Write(11, g.Key+": ")

		r.pdf.SetFont(fontFamily, "", 7.6)
		r.setText(colorBody)
		r.pdf.Write(11, g.Value)
		r.pdf.Ln(12.5)
	}
	r.pdf.Ln(6)
}

func (r *renderer) drawCertifications(certs []profile.Certification) {
	r.ensureSpace(22 + 13)
	r.drawSectionHeading("CERTIFICATIONS")

	for _, c := range certs {
		r.ensureSpace(13)
		r.pdf.SetX(marginX)
		r.pdf.SetFont(fontFamily, "B", 7.6)
		r.setText(colorStrong)
		r.pdf.Write(11, c.Title)

		r.pdf.SetFont(fontFamily, "", 7.4)
		r.setText(colorBody)
		r.pdf.Write(11, fmt.Sprintf(" - %s · %s · ID %s", c.Issuer, c.Issued, c.CredentialID))
		r.pdf.Ln(12.5)
	}
}
