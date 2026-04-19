package services

import (
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// MergePDFs merges multiple input PDF files into a single output PDF.
func MergePDFs(outputFile string, inputFiles []string) error {
	// Let pdfcpu default configuration apply
	conf := model.NewDefaultConfiguration()
	return api.MergeCreateFile(inputFiles, outputFile, false, conf)
}

// SplitPDF splits a multi-page PDF into single-page PDFs in the output directory.
// For a file "doc.pdf", it will create "doc_page_1.pdf", etc., inside outputDir.
func SplitPDF(inputFile, outputDir string) error {
	conf := model.NewDefaultConfiguration()
	// Span of 1 means 1 page per split file
	return api.SplitFile(inputFile, outputDir, 1, conf)
}
