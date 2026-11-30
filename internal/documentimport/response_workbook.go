package documentimport

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"io"
	"path"
	"strconv"
	"strings"
)

// ResponseWorkbookRows reads a literal Question / Answer register. Values
// remain linked to their real worksheet and coordinate. Formulas are never evaluated.
const MaxResponseWorkbookBytes = 2 << 20

func ResponseWorkbookRows(ctx context.Context, data []byte) ([]evidence.WorkbookRow, error) {
	if len(data) == 0 || len(data) > MaxResponseWorkbookBytes {
		return nil, fmt.Errorf("Select an Excel workbook of up to 2 MB")
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("Select a valid .xlsx workbook")
	}
	policy := DefaultExtractionPolicy()
	policy.MaxCellBytes = 4000
	if err := validateArchive(archive.File, policy); err != nil {
		return nil, fmt.Errorf("The workbook exceeds the import limits")
	}
	files := make(map[string]*zip.File, len(archive.File))
	var expanded uint64
	for _, f := range archive.File {
		expanded += f.UncompressedSize64
		if expanded > 12<<20 || files[f.Name] != nil {
			return nil, fmt.Errorf("The workbook exceeds the import limits")
		}
		files[f.Name] = f
	}
	var book struct {
		Sheets []struct {
			Name string `xml:"name,attr"`
			ID   string `xml:"id,attr"`
		} `xml:"sheets>sheet"`
	}
	var relationships struct {
		Items []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
			Type   string `xml:"Type,attr"`
			Mode   string `xml:"TargetMode,attr"`
		} `xml:"Relationship"`
	}
	if readWorkbookXML(files["xl/workbook.xml"], &book) != nil ||
		readWorkbookXML(files["xl/_rels/workbook.xml.rels"], &relationships) != nil ||
		len(book.Sheets) == 0 || len(book.Sheets) > 12 {
		return nil, fmt.Errorf("The workbook must contain between 1 and 12 worksheets")
	}
	paths := map[string]string{}
	for _, item := range relationships.Items {
		if item.Mode != "" || !strings.HasSuffix(item.Type, "/worksheet") {
			continue
		}
		name := path.Clean(path.Join("xl", item.Target))
		if strings.HasPrefix(item.Target, "/") {
			name = path.Clean(strings.TrimPrefix(item.Target, "/"))
		}
		if strings.HasPrefix(name, "xl/worksheets/") {
			paths[item.ID] = name
		}
	}
	var shared []string
	if f := files["xl/sharedStrings.xml"]; f != nil {
		shared, err = readSharedStrings(ctx, f, policy)
		if err != nil {
			return nil, fmt.Errorf("Workbook text could not be read")
		}
	}
	out := make([]evidence.WorkbookRow, 0)
	for _, sheet := range book.Sheets {
		rows, err := readResponseWorksheet(ctx, files[paths[sheet.ID]], sheet.Name, shared, 200-len(out))
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("Use Question and Answer in columns A and B of the first row")
	}
	return out, nil
}

func readWorkbookXML(file *zip.File, target any) error {
	if file == nil {
		return io.ErrUnexpectedEOF
	}
	reader, err := file.Open()
	if err != nil {
		return err
	}
	defer reader.Close()
	return xml.NewDecoder(reader).Decode(target)
}

func readResponseWorksheet(ctx context.Context, file *zip.File, sheet string, shared []string, remaining int) ([]evidence.WorkbookRow, error) {
	if file == nil {
		return nil, fmt.Errorf("A worksheet source could not be read")
	}
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	decoder := xml.NewDecoder(reader)
	var result []evidence.WorkbookRow
	header := false
	last := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		token, err := decoder.Token()
		if err == io.EOF {
			return result, nil
		}
		if err != nil {
			return nil, fmt.Errorf("A worksheet contains invalid XML")
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "row" {
			continue
		}
		var row struct {
			Number int `xml:"r,attr"`
			Cells  []struct {
				Ref     string    `xml:"r,attr"`
				Type    string    `xml:"t,attr"`
				Formula *struct{} `xml:"f"`
				Value   string    `xml:"v"`
				Inline  struct {
					Text string `xml:"t"`
					Runs []struct {
						Text string `xml:"t"`
					} `xml:"r"`
				} `xml:"is"`
			} `xml:"c"`
		}
		if decoder.DecodeElement(&row, &start) != nil || row.Number <= last || row.Number > 10000 {
			return nil, fmt.Errorf("A worksheet row is missing its original position")
		}
		last = row.Number
		number := strconv.Itoa(row.Number)
		item := evidence.WorkbookRow{Sheet: sheet, Cell: "B" + number}
		values := map[string]string{}
		for _, cell := range row.Cells {
			if cell.Ref != "A"+number && cell.Ref != item.Cell {
				continue
			}
			if _, exists := values[cell.Ref]; exists {
				item.Issue = "Duplicate source cell"
				continue
			}
			raw := cell.Value
			switch {
			case cell.Formula != nil:
				item.Issue = "Formula cells require a pasted value"
			case cell.Type == "e":
				item.Issue = "Spreadsheet error"
			case cell.Type == "s":
				index, err := strconv.Atoi(raw)
				if err != nil || index < 0 || index >= len(shared) {
					item.Issue = "Invalid workbook text"
				} else {
					raw = shared[index]
				}
			case cell.Type == "inlineStr":
				var inline strings.Builder
				inline.WriteString(cell.Inline.Text)
				for _, part := range cell.Inline.Runs {
					inline.WriteString(part.Text)
				}
				raw = inline.String()
			}
			if len(raw) > 4000 {
				item.Issue = "Cell exceeds 4,000 bytes"
				raw = ""
			}
			values[cell.Ref] = raw
		}
		item.Question, item.Value = values["A"+number], values[item.Cell]
		if row.Number == 1 {
			header = item.Issue == "" && strings.EqualFold(strings.TrimSpace(item.Question), "Question") &&
				strings.EqualFold(strings.TrimSpace(item.Value), "Answer")
			if !header {
				return nil, nil
			}
			continue
		}
		if !header || item.Question == "" && item.Value == "" && item.Issue == "" {
			continue
		}
		if len(result) == remaining {
			return nil, fmt.Errorf("Use at most 200 response rows across the workbook")
		}
		result = append(result, item)
	}
}
