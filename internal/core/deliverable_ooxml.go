package core

// Minimal-but-valid OOXML packages (PPTX/XLSX) via stdlib zip+XML.
// Structure follows ECMA-376 package conventions: content types,
// rels, one slide master/layout/theme for PPTX; workbook+styles+
// one worksheet (inline strings, numeric cells typed) for XLSX.

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	nsRel   = "http://schemas.openxmlformats.org/package/2006/relationships"
	nsR     = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	nsA     = "http://schemas.openxmlformats.org/drawingml/2006/main"
	nsP     = "http://schemas.openxmlformats.org/presentationml/2006/main"
	relType = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
)

// ---------- PPTX ----------

func (in DeliverableInput) pptxBytes() ([]byte, error) {
	slides := append([]DeliverableSlide{{Title: in.Title, Bullets: []string{in.Subtitle}}}, in.Slides...)
	parts := map[string]string{}
	var ct, presRels, sldIds strings.Builder
	ct.WriteString(xmlDecl + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/ppt/presentation.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml"/>` +
		`<Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml"/>` +
		`<Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml"/>` +
		`<Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>` +
		`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>`)
	presRels.WriteString(xmlDecl + `<Relationships xmlns="` + nsRel + `">` +
		`<Relationship Id="rId1" Type="` + relType + `slideMaster" Target="slideMasters/slideMaster1.xml"/>` +
		`<Relationship Id="rId2" Type="` + relType + `theme" Target="theme/theme1.xml"/>`)
	for i, sl := range slides {
		n := i + 1
		ct.WriteString(fmt.Sprintf(`<Override PartName="/ppt/slides/slide%d.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slide+xml"/>`, n))
		presRels.WriteString(fmt.Sprintf(`<Relationship Id="rId%d" Type="%sslide" Target="slides/slide%d.xml"/>`, n+2, relType, n))
		sldIds.WriteString(fmt.Sprintf(`<p:sldId id="%d" r:id="rId%d"/>`, 255+n, n+2))
		parts[fmt.Sprintf("ppt/slides/slide%d.xml", n)] = slideXML(sl, i == 0)
		parts[fmt.Sprintf("ppt/slides/_rels/slide%d.xml.rels", n)] = xmlDecl +
			`<Relationships xmlns="` + nsRel + `"><Relationship Id="rId1" Type="` + relType +
			`slideLayout" Target="../slideLayouts/slideLayout1.xml"/></Relationships>`
	}
	ct.WriteString(`</Types>`)
	presRels.WriteString(`</Relationships>`)
	parts["[Content_Types].xml"] = ct.String()
	parts["_rels/.rels"] = xmlDecl + `<Relationships xmlns="` + nsRel + `">` +
		`<Relationship Id="rId1" Type="` + relType + `officeDocument" Target="ppt/presentation.xml"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`
	parts["docProps/core.xml"] = corePropsXML(in.Title)
	parts["ppt/presentation.xml"] = xmlDecl + `<p:presentation xmlns:a="` + nsA + `" xmlns:r="` + nsR + `" xmlns:p="` + nsP + `">` +
		`<p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst>` +
		`<p:sldIdLst>` + sldIds.String() + `</p:sldIdLst>` +
		`<p:sldSz cx="12192000" cy="6858000" type="screen16x9"/><p:notesSz cx="6858000" cy="9144000"/></p:presentation>`
	parts["ppt/_rels/presentation.xml.rels"] = presRels.String()
	parts["ppt/slideMasters/slideMaster1.xml"] = xmlDecl + `<p:sldMaster xmlns:a="` + nsA + `" xmlns:r="` + nsR + `" xmlns:p="` + nsP + `">` +
		`<p:cSld><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>` +
		`<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr></p:spTree></p:cSld>` +
		`<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>` +
		`<p:sldLayoutIdLst><p:sldLayoutId id="2147483649" r:id="rId1"/></p:sldLayoutIdLst>` +
		`<p:txStyles><p:titleStyle/><p:bodyStyle/><p:otherStyle/></p:txStyles></p:sldMaster>`
	parts["ppt/slideMasters/_rels/slideMaster1.xml.rels"] = xmlDecl + `<Relationships xmlns="` + nsRel + `">` +
		`<Relationship Id="rId1" Type="` + relType + `slideLayout" Target="../slideLayouts/slideLayout1.xml"/>` +
		`<Relationship Id="rId2" Type="` + relType + `theme" Target="../theme/theme1.xml"/></Relationships>`
	parts["ppt/slideLayouts/slideLayout1.xml"] = xmlDecl + `<p:sldLayout xmlns:a="` + nsA + `" xmlns:r="` + nsR + `" xmlns:p="` + nsP + `" type="blank">` +
		`<p:cSld name="Blank"><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>` +
		`<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr></p:spTree></p:cSld>` +
		`<p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sldLayout>`
	parts["ppt/slideLayouts/_rels/slideLayout1.xml.rels"] = xmlDecl + `<Relationships xmlns="` + nsRel + `">` +
		`<Relationship Id="rId1" Type="` + relType + `slideMaster" Target="../slideMasters/slideMaster1.xml"/></Relationships>`
	parts["ppt/theme/theme1.xml"] = pptxThemeXML
	return zipPackage(parts)
}

func textBox(id int, name string, x, y, cx, cy int, paras string) string {
	return fmt.Sprintf(`<p:sp><p:nvSpPr><p:cNvPr id="%d" name="%s"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr>`+
		`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>`+
		`<p:txBody><a:bodyPr wrap="square"><a:normAutofit/></a:bodyPr><a:lstStyle/>%s</p:txBody></p:sp>`,
		id, name, x, y, cx, cy, paras)
}

func para(text string, size int, bold, bullet bool) string {
	b := ""
	if bold {
		b = ` b="1"`
	}
	pPr := `<a:pPr><a:buNone/></a:pPr>`
	if bullet {
		pPr = `<a:pPr marL="228600" indent="-228600"><a:buFont typeface="Arial"/><a:buChar char="•"/></a:pPr>`
	}
	return `<a:p>` + pPr + fmt.Sprintf(`<a:r><a:rPr lang="zh-TW" sz="%d"%s><a:solidFill><a:srgbClr val="1D1D1F"/></a:solidFill></a:rPr><a:t>%s</a:t></a:r></a:p>`,
		size, b, xmlEsc(text))
}

func slideXML(sl DeliverableSlide, cover bool) string {
	titleSize, titleY := 3200, 457200
	if cover {
		titleSize, titleY = 4400, 2286000
	}
	var body strings.Builder
	for _, bullet := range sl.Bullets {
		if strings.TrimSpace(bullet) == "" {
			continue
		}
		body.WriteString(para(bullet, 2000, false, !cover))
	}
	if body.Len() == 0 {
		body.WriteString(para("", 2000, false, false))
	}
	return xmlDecl + `<p:sld xmlns:a="` + nsA + `" xmlns:r="` + nsR + `" xmlns:p="` + nsP + `">` +
		`<p:cSld><p:bg><p:bgPr><a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill><a:effectLst/></p:bgPr></p:bg><p:spTree>` +
		`<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>` +
		`<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>` +
		textBox(2, "Title", 685800, titleY, 10820400, 1143000, para(sl.Title, titleSize, true, false)) +
		textBox(3, "Body", 685800, titleY+1371600, 10820400, 4572000, body.String()) +
		`</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>`
}

const pptxThemeXML = xmlDecl + `<a:theme xmlns:a="` + nsA + `" name="HerdingCats"><a:themeElements>` +
	`<a:clrScheme name="HerdingCats"><a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1><a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1>` +
	`<a:dk2><a:srgbClr val="1F3864"/></a:dk2><a:lt2><a:srgbClr val="FFF4E0"/></a:lt2><a:accent1><a:srgbClr val="F5A623"/></a:accent1>` +
	`<a:accent2><a:srgbClr val="2E75B6"/></a:accent2><a:accent3><a:srgbClr val="548235"/></a:accent3><a:accent4><a:srgbClr val="BF8F00"/></a:accent4>` +
	`<a:accent5><a:srgbClr val="7030A0"/></a:accent5><a:accent6><a:srgbClr val="C55A11"/></a:accent6>` +
	`<a:hlink><a:srgbClr val="0563C1"/></a:hlink><a:folHlink><a:srgbClr val="954F72"/></a:folHlink></a:clrScheme>` +
	`<a:fontScheme name="HerdingCats"><a:majorFont><a:latin typeface="Microsoft JhengHei"/><a:ea typeface="Microsoft JhengHei"/><a:cs typeface=""/></a:majorFont>` +
	`<a:minorFont><a:latin typeface="Microsoft JhengHei"/><a:ea typeface="Microsoft JhengHei"/><a:cs typeface=""/></a:minorFont></a:fontScheme>` +
	`<a:fmtScheme name="HerdingCats"><a:fillStyleLst>` +
	`<a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:fillStyleLst>` +
	`<a:lnStyleLst>` +
	`<a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>` +
	`<a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>` +
	`<a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln></a:lnStyleLst>` +
	`<a:effectStyleLst><a:effectStyle><a:effectLst/></a:effectStyle><a:effectStyle><a:effectLst/></a:effectStyle><a:effectStyle><a:effectLst/></a:effectStyle></a:effectStyleLst>` +
	`<a:bgFillStyleLst>` +
	`<a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:bgFillStyleLst>` +
	`</a:fmtScheme></a:themeElements></a:theme>`

// ---------- XLSX ----------

func colName(n int) string { // 0-based -> A, B, ... AA
	s := ""
	for n++; n > 0; n = (n - 1) / 26 {
		s = string(rune('A'+(n-1)%26)) + s
	}
	return s
}

func sheetNameSafe(name string) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
	if name == "" {
		name = "Sheet1"
	}
	return truncateRunes(name, 31)
}

func (in DeliverableInput) xlsxBytes() ([]byte, error) {
	table := in.Table
	cols := 0
	for _, row := range table {
		if len(row) > cols {
			cols = len(row)
		}
	}
	var sheet strings.Builder
	sheet.WriteString(xmlDecl + `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	if len(table) > 0 && cols > 0 {
		sheet.WriteString(fmt.Sprintf(`<dimension ref="A1:%s%d"/>`, colName(cols-1), len(table)))
	}
	sheet.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`)
	// Column widths from longest cell (capped).
	sheet.WriteString(`<cols>`)
	for c := 0; c < cols; c++ {
		w := 10
		for _, row := range table {
			if c < len(row) {
				if l := len([]rune(row[c]))*2 + 2; l > w {
					w = l
				}
			}
		}
		if w > 48 {
			w = 48
		}
		sheet.WriteString(fmt.Sprintf(`<col min="%d" max="%d" width="%d" customWidth="1"/>`, c+1, c+1, w))
	}
	sheet.WriteString(`</cols><sheetData>`)
	for r, row := range table {
		sheet.WriteString(fmt.Sprintf(`<row r="%d">`, r+1))
		for c := 0; c < cols; c++ {
			cell := ""
			if c < len(row) {
				cell = row[c]
			}
			ref := fmt.Sprintf("%s%d", colName(c), r+1)
			style := ""
			if r == 0 {
				style = ` s="1"`
			}
			if num, err := strconv.ParseFloat(strings.TrimSpace(cell), 64); err == nil && r > 0 && strings.TrimSpace(cell) != "" {
				sheet.WriteString(fmt.Sprintf(`<c r="%s"%s><v>%s</v></c>`, ref, style, strconv.FormatFloat(num, 'g', -1, 64)))
			} else {
				// inlineStr: text is never interpreted as a formula.
				sheet.WriteString(fmt.Sprintf(`<c r="%s"%s t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, style, xmlEsc(cell)))
			}
		}
		sheet.WriteString(`</row>`)
	}
	sheet.WriteString(`</sheetData></worksheet>`)

	parts := map[string]string{
		"[Content_Types].xml": xmlDecl + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
			`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
			`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
			`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/></Types>`,
		"_rels/.rels": xmlDecl + `<Relationships xmlns="` + nsRel + `">` +
			`<Relationship Id="rId1" Type="` + relType + `officeDocument" Target="xl/workbook.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`,
		"docProps/core.xml": corePropsXML(in.Title),
		"xl/workbook.xml": xmlDecl + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="` + nsR + `">` +
			`<sheets><sheet name="` + xmlEsc(sheetNameSafe(firstNonEmpty(in.SheetName, in.Title))) + `" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": xmlDecl + `<Relationships xmlns="` + nsRel + `">` +
			`<Relationship Id="rId1" Type="` + relType + `worksheet" Target="worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId2" Type="` + relType + `styles" Target="styles.xml"/></Relationships>`,
		"xl/styles.xml": xmlDecl + `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
			`<fonts count="2"><font><sz val="11"/><name val="Microsoft JhengHei"/></font>` +
			`<font><b/><sz val="11"/><name val="Microsoft JhengHei"/></font></fonts>` +
			`<fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill>` +
			`<fill><patternFill patternType="solid"><fgColor rgb="FFFFF4E0"/><bgColor rgb="FFFFF4E0"/></patternFill></fill></fills>` +
			`<borders count="1"><border/></borders>` +
			`<cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/>` +
			`<xf numFmtId="0" fontId="1" fillId="2" borderId="0" applyFont="1" applyFill="1"/></cellXfs></styleSheet>`,
		"xl/worksheets/sheet1.xml": sheet.String(),
	}
	return zipPackage(parts)
}
