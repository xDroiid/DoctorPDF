package services

import (
	"fmt"
	"os/exec"

	"doctor-pdf/backend/logger"
	"go.uber.org/zap"
)

// ConvertToDocx uses LibreOffice headless mode to convert a PDF to a DOCX.
func ConvertToDocx(inputFile, outputDir string) error {
	loCmd := "soffice"
	if _, err := exec.LookPath(loCmd); err != nil {
		logger.Log.Warn("LibreOffice soffice executable not found in PATH", zap.Error(err))
	}

	cmd := exec.Command(loCmd,
		"--headless",
		"--infilter=writer_pdf_import",
		"--convert-to",
		"docx",
		"--outdir",
		outputDir,
		inputFile,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("libreoffice convert error: %v, output: %s", err, string(out))
	}
	return nil
}
