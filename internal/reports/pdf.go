package reports

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

// ErrChromeUnavailable reports that no Chrome/Chromium executable could be
// found. HTML rendering and Slack delivery do not depend on it.
var ErrChromeUnavailable = errors.New("reports: Chrome/Chromium executable not found")

// DefaultPDFTimeout bounds one print-to-PDF conversion.
const DefaultPDFTimeout = 45 * time.Second

// PDFRenderer converts the rendered HTML document to PDF bytes.
type PDFRenderer interface {
	RenderPDF(ctx context.Context, html []byte) ([]byte, error)
}

// ChromePDF renders PDFs with chromedp against a local Chrome/Chromium.
type ChromePDF struct {
	// ExecPath is the browser executable. Empty means discover at render time.
	ExecPath string
	// Timeout bounds the browser context. Zero means DefaultPDFTimeout.
	Timeout time.Duration
}

// NewChromePDF discovers the Chrome/Chromium executable early and returns a
// renderer. Discovery checks CHROME_PATH first, then PATH, then the standard
// macOS application bundle.
func NewChromePDF(timeout time.Duration) (*ChromePDF, error) {
	path, err := FindChrome()
	if err != nil {
		return nil, err
	}
	return &ChromePDF{ExecPath: path, Timeout: timeout}, nil
}

// FindChrome resolves the browser executable. It never returns a path that is
// not a regular executable file.
func FindChrome() (string, error) {
	if configured := strings.TrimSpace(os.Getenv("CHROME_PATH")); configured != "" {
		if isExecutable(configured) {
			return configured, nil
		}
		return "", fmt.Errorf("%w: CHROME_PATH %q is not executable", ErrChromeUnavailable, configured)
	}
	for _, name := range []string{
		"google-chrome",
		"google-chrome-stable",
		"chromium",
		"chromium-browser",
		"headless_shell",
	} {
		if path, err := exec.LookPath(name); err == nil && isExecutable(path) {
			return path, nil
		}
	}
	for _, fixed := range []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"/usr/bin/google-chrome",
		"/usr/bin/chromium",
		"/usr/bin/chromium-browser",
	} {
		if isExecutable(fixed) {
			return fixed, nil
		}
	}
	return "", fmt.Errorf("%w: set CHROME_PATH or install Chrome/Chromium", ErrChromeUnavailable)
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode().Perm()&0o111 != 0
}

// RenderPDF prints html to A4 PDF with chromedp. The browser runs headless
// with --no-sandbox and --disable-gpu at a fixed 1280x1024 viewport.
func (c *ChromePDF) RenderPDF(ctx context.Context, html []byte) ([]byte, error) {
	if len(bytes.TrimSpace(html)) == 0 {
		return nil, errors.New("reports: empty HTML document")
	}
	execPath := c.ExecPath
	if execPath == "" {
		discovered, err := FindChrome()
		if err != nil {
			return nil, err
		}
		execPath = discovered
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = DefaultPDFTimeout
	}

	allocatorOptions := slices.Clone(chromedp.DefaultExecAllocatorOptions[:])
	allocatorOptions = append(allocatorOptions,
		chromedp.ExecPath(execPath),
		chromedp.NoSandbox,
		chromedp.DisableGPU,
		chromedp.WindowSize(1280, 1024),
	)
	allocatorCtx, cancelAllocator := chromedp.NewExecAllocator(ctx, allocatorOptions...)
	defer cancelAllocator()
	browserCtx, cancelBrowser := chromedp.NewContext(allocatorCtx)
	defer cancelBrowser()
	renderCtx, cancelTimeout := context.WithTimeout(browserCtx, timeout)
	defer cancelTimeout()

	dataURL := "data:text/html;charset=utf-8;base64," +
		base64.StdEncoding.EncodeToString(html)
	if err := chromedp.Do(renderCtx, chromedp.Navigate(dataURL)); err != nil {
		return nil, fmt.Errorf("reports: load report HTML in Chrome: %w", err)
	}
	pdf, err := chromedp.Run(renderCtx, chromedp.PrintToPDF(
		chromedp.PDFPaper(chromedp.PaperA4),
		chromedp.PDFPrintBackground(),
	))
	if err != nil {
		return nil, fmt.Errorf("reports: print report to PDF: %w", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return nil, errors.New("reports: Chrome returned a non-PDF document")
	}
	return pdf, nil
}

// DefaultPDFOutputName is the CLI default PDF filename for a business date.
func DefaultPDFOutputName(date Date) string {
	return filepath.Join(".", "daily-"+date.String()+".pdf")
}
