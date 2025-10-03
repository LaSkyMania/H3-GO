package pdf

import (
	"fmt"
	"path/filepath"

	"mygeneratorprime/pirate"

	"github.com/phpdave11/gofpdf"
)

type PdfSaver struct {
	OutputDir string
}

func New(outputDir string) (*PdfSaver, error) {
	if outputDir == "" {
		return nil, fmt.Errorf("dossier vide")
	}
	return &PdfSaver{OutputDir: outputDir}, nil
}

func (p *PdfSaver) Save(pt pirate.Pirate) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("WANTED - "+pt.Name, false)
	pdf.AddPage()
	pdf.ImageOptions("images/wantedVierge.jpg", 0, 0, 210, 0, false, gofpdf.ImageOptions{ReadDpi: true}, 0, "")
	pdf.SetY(225)
	pdf.SetFont("Arial", "B", float64(len(pt.Name)/2+32))
	pdf.SetTextColor(59, 44, 41)
	pdf.CellFormat(0, 10, pt.Name, "", 1, "C", false, 0, "")
	pdf.Ln(2)
	imgW := 170.0
	imgH := 128.0
	imgX := (210.0 - imgW) / 2.0
	imgY := 65.0
	opts := gofpdf.ImageOptions{ReadDpi: true}
	pdf.ImageOptions(pt.Img, imgX, imgY, imgW, imgH, false, opts, 0, "")
	pdf.SetY(255)
	pdf.SetFont("Arial", "B", float64(len(pt.Prime)/2+32))
	pdf.CellFormat(0, 10, pt.Prime, "", 1, "C", false, 0, "")
	f := filepath.Join(p.OutputDir, "WANTED_"+pt.Name+".pdf")
	fmt.Println("Création de", pt.Name+".pdf")
	return pdf.OutputFileAndClose(f)
}
