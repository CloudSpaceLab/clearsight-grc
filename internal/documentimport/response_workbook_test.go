package documentimport

import (
	"context"
	"testing"
)

func TestResponseWorkbookRowsKeepExactSourceAndRejectFormula(t *testing.T) {
	data := zipFixture(t, map[string][]byte{
		"xl/workbook.xml":            []byte(`<workbook xmlns:r="urn:relationships"><sheets><sheet name="November Privacy" sheetId="2" r:id="rId2"/></sheets></workbook>`),
		"xl/_rels/workbook.xml.rels": []byte(`<Relationships><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet2.xml"/></Relationships>`),
		"xl/sharedStrings.xml":       []byte(`<sst><si><t>Response retained</t></si></sst>`),
		"xl/worksheets/sheet2.xml": []byte(`<worksheet><sheetData>
			<row r="1"><c r="A1" t="inlineStr"><is><t>Question</t></is></c><c r="B1" t="inlineStr"><is><t>Answer</t></is></c></row>
			<row r="2"><c r="A2" t="inlineStr"><is><t>Control description</t></is></c><c r="B2" t="s"><v>0</v></c></row>
			<row r="4"><c r="A4" t="inlineStr"><is><t>Required date</t></is></c></row>
			<row r="8"><c r="A8" t="inlineStr"><is><t>Due date</t></is></c><c r="B8"><f>TODAY()</f><v>1</v></c></row>
			<row r="9"><c r="A9" t="inlineStr"><is><t>Answer</t></is></c><c r="B9" t="e"><v>#N/A</v></c></row>
		</sheetData></worksheet>`),
	})
	rows, err := ResponseWorkbookRows(context.Background(), data)
	if err != nil || len(rows) != 4 {
		t.Fatalf("rows %v, error %v", rows, err)
	}
	if rows[0].Sheet != "November Privacy" || rows[0].Cell != "B2" || rows[0].Value != "Response retained" ||
		rows[1].Cell != "B4" || rows[1].Value != "" || rows[2].Issue == "" || rows[3].Issue == "" {
		t.Fatalf("incorrect worksheet mapping: %+v", rows)
	}
}
