package services

import (
	"fmt"
	"os/exec"

	"doctor-pdf/backend/logger"
	"go.uber.org/zap"
)

// CompressPDF uses Ghostscript to reduce the size of a PDF using the /screen setting.
func CompressPDF(inputFile, outputFile string) error {
	gsCmd := "gswin64c"
	if _, err := exec.LookPath("gs"); err == nil {
		gsCmd = "gs"
	} else if _, err := exec.LookPath("gswin64c"); err != nil {
		logger.Log.Warn("Ghostscript executable not found in PATH", zap.Error(err))
	}

	cmd := exec.Command(gsCmd,
		"-sDEVICE=pdfwrite",
		"-dCompatibilityLevel=1.4",
		"-dPDFSETTINGS=/screen", // Low quality, smallest size. Can use /ebook for medium
		"-dNOPAUSE",
		"-dQUIET",
		"-dBATCH",
		fmt.Sprintf("-sOutputFile=%s", outputFile),
		inputFile,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ghostscript compress error: %v, output: %s", err, string(out))
	}
	return nil
}

// ConvertToImage uses Ghostscript to convert the PDF into JPEG images.
func ConvertToImage(inputFile, outputPattern string) error {
	gsCmd := "gswin64c"
	if _, err := exec.LookPath("gs"); err == nil {
		gsCmd = "gs"
	}

	cmd := exec.Command(gsCmd,
		"-sDEVICE=jpeg",
		"-r150", // 150 DPI resolution
		"-dNOPAUSE",
		"-dQUIET",
		"-dBATCH",
		fmt.Sprintf("-sOutputFile=%s", outputPattern), // e.g., output_page_%d.jpg
		inputFile,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ghostscript image convert error: %v, output: %s", err, string(out))
	}
	return nil
}

// ExtractFirstPageImage extracts the first page as a preview.
func ExtractFirstPageImage(inputFile, outputFile string) error {
	gsCmd := "gswin64c"
	if _, err := exec.LookPath("gs"); err == nil {
		gsCmd = "gs"
	}

	cmd := exec.Command(gsCmd,
		"-sDEVICE=jpeg",
		"-dFirstPage=1",
		"-dLastPage=1",
		"-r72", // lower resolution for preview
		"-dNOPAUSE",
		"-dQUIET",
		"-dBATCH",
		fmt.Sprintf("-sOutputFile=%s", outputFile),
		inputFile,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ghostscript preview error: %v, output: %s", err, string(out))
	}
	return nil
}
