package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func createUtilitiesTab(result *widget.Label) (*fyne.Container, func(string), func(string), *FileDropArea, *FileDropArea) {
	// Create a new Label for utilities tab results
	utilitiesResult := widget.NewLabel(T("extract.results_placeholder"))
	utilitiesResult.Wrapping = fyne.TextWrapWord
	utilitiesResultScroll := container.NewScroll(utilitiesResult)
	utilitiesResultScroll.SetMinSize(fyne.NewSize(850, 200))

	// Create file selection widgets for MKV operations
	mkvFileLabel := widget.NewLabel(T("utilities.no_mkv"))
	selectMkvBtn := widget.NewButton(T("utilities.select_mkv"), func() {
		fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, fyne.CurrentApp().Driver().AllWindows()[0])
				return
			}
			if reader == nil {
				return
			}

			filePath := reader.URI().Path()
			if !strings.HasSuffix(strings.ToLower(filePath), ".mkv") {
				dialog.ShowInformation(T("common.error"), T("insert.invalid_video"), fyne.CurrentApp().Driver().AllWindows()[0])
				return
			}

			mkvFileLabel.SetText(filePath)
			utilitiesResult.SetText(setLogMessage(LogInfo, "MKV File Selected", "Selected MKV file: "+filePath))
		}, fyne.CurrentApp().Driver().AllWindows()[0])
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".mkv"}))
		fd.Show()
	})

	// Create file selection widgets for SRT operations
	srtFileLabel := widget.NewLabel("No SRT file selected")
	selectSrtBtn := widget.NewButton("Select SRT File", func() {
		fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, fyne.CurrentApp().Driver().AllWindows()[0])
				return
			}
			if reader == nil {
				return
			}

			filePath := reader.URI().Path()
			if !strings.HasSuffix(strings.ToLower(filePath), ".srt") {
				dialog.ShowInformation("Invalid File", "Please select an SRT file", fyne.CurrentApp().Driver().AllWindows()[0])
				return
			}

			srtFileLabel.SetText(filePath)
			utilitiesResult.SetText(setLogMessage(LogInfo, "SRT File Selected", "Selected SRT file: "+filePath))
		}, fyne.CurrentApp().Driver().AllWindows()[0])
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".srt"}))
		fd.Show()
	})

	// Create MKV utility operations
	mkvInfoBtn := widget.NewButton(T("utilities.mkv_info"), func() {
		mkvPath := mkvFileLabel.Text
		if mkvPath == T("utilities.no_mkv") {
			dialog.ShowInformation(T("common.error"), T("utilities.no_mkv"), fyne.CurrentApp().Driver().AllWindows()[0])
			return
		}

		utilitiesResult.SetText(setLogMessage(LogInfo, "Getting MKV Information", "Getting MKV information...\n"))

		// Run mkvinfo command
		go func() {
			var cmd *exec.Cmd
			// Since mkvinfo is part of the same package as mkvextract and mkvmerge,
			// we can derive its path from the mkvextract path if available
			if mkvextractBinaryPath != "" {
				// Get the directory of mkvextract and use it for mkvinfo
				mkvToolsDir := filepath.Dir(mkvextractBinaryPath)
				mkvinfoPath := filepath.Join(mkvToolsDir, "mkvinfo")

				// Check if mkvinfo exists at the expected path
				if _, err := os.Stat(mkvinfoPath); err == nil {
					cmd = exec.Command(mkvinfoPath, mkvPath)
					fmt.Println("[DEBUG] Using derived mkvinfo path:", mkvinfoPath)
				} else {
					// Fallback to PATH lookup
					cmd = exec.Command("mkvinfo", mkvPath)
					fmt.Println("[DEBUG] Could not find mkvinfo at derived path, using default PATH lookup")
				}
			} else {
				// Fallback to PATH lookup
				cmd = exec.Command("mkvinfo", mkvPath)
				fmt.Println("[DEBUG] No stored mkvextract path to derive mkvinfo path from, using default PATH lookup")
			}
			output, err := cmd.CombinedOutput()

			fyne.Do(func() {
				if err != nil {
					utilitiesResult.SetText(utilitiesResult.Text + "\nError: " + err.Error())
					return
				}

				utilitiesResult.SetText(setLogMessage(LogSuccess, "MKV Information", "MKV Information for: "+mkvPath+"\n\n"+string(output)))
			})
		}()
	})

	mkvExtractChaptersBtn := widget.NewButton(T("utilities.extract_chapters"), func() {
		mkvPath := mkvFileLabel.Text
		if mkvPath == T("utilities.no_mkv") {
			dialog.ShowInformation(T("common.error"), T("utilities.no_mkv"), fyne.CurrentApp().Driver().AllWindows()[0])
			return
		}

		// Get output directory (same as MKV file)
		dir := filepath.Dir(mkvPath)
		baseName := filepath.Base(mkvPath)
		baseName = strings.TrimSuffix(baseName, filepath.Ext(baseName))
		outputPath := filepath.Join(dir, baseName+"_chapters.txt")

		utilitiesResult.SetText(setLogMessage(LogInfo, "Extracting Chapters", "Extracting chapters to: "+outputPath+"\n"))

		// Run mkvextract command for chapters
		go func() {
			cmd := NewMkvextractCmd(mkvPath, "chapters", outputPath)
			AppLog("DEBUG", "Chapters extraction using mkvextract")
			output, err := cmd.CombinedOutput()

			fyne.Do(func() {
				if err != nil {
					utilitiesResult.SetText(utilitiesResult.Text + "\nError: " + err.Error())
					return
				}

				utilitiesResult.SetText(setLogMessage(LogSuccess, "Chapters Extracted", utilitiesResult.Text+"\nChapters extracted successfully to: "+outputPath+"\n"+string(output)))
			})
		}()
	})

	// Create SRT utility operations
	srtFixEncodingBtn := widget.NewButton("Fix SRT Encoding", func() {
		srtPath := srtFileLabel.Text
		if srtPath == "No SRT file selected" {
			dialog.ShowInformation("No File Selected", "Please select an SRT file first", fyne.CurrentApp().Driver().AllWindows()[0])
			return
		}

		utilitiesResult.SetText(setLogMessage(LogInfo, "Fixing SRT Encoding", "Fixing SRT encoding...\n"))

		// Run iconv command to fix encoding
		go func() {
			// Create a backup of the original file
			backupPath := srtPath + ".bak"
			if err := copyFile(srtPath, backupPath); err != nil {
				fyne.Do(func() {
					utilitiesResult.SetText(utilitiesResult.Text + "\nError creating backup: " + err.Error())
				})
				return
			}

			// Try to detect and convert encoding to UTF-8
			cmd := exec.Command("iconv", "-f", "ISO-8859-1", "-t", "UTF-8", srtPath, "-o", srtPath+".tmp")
			output, err := cmd.CombinedOutput()

			fyne.Do(func() {
				if err != nil {
					utilitiesResult.SetText(utilitiesResult.Text + "\nError: " + err.Error())
					return
				}

				// Replace original with converted file
				if err := os.Rename(srtPath+".tmp", srtPath); err != nil {
					utilitiesResult.SetText(utilitiesResult.Text + "\nError replacing file: " + err.Error())
					return
				}

				utilitiesResult.SetText(setLogMessage(LogSuccess, "SRT Encoding Fixed", utilitiesResult.Text+"\nSRT encoding fixed successfully.\nOriginal backup saved to: "+backupPath+"\n"+string(output)))
			})
		}()
	})

	srtFixTimingBtn := widget.NewButton("Fix SRT Timing", func() {
		srtPath := srtFileLabel.Text
		if srtPath == "No SRT file selected" {
			dialog.ShowInformation("No File Selected", "Please select an SRT file first", fyne.CurrentApp().Driver().AllWindows()[0])
			return
		}

		// Show dialog to get timing offset
		offsetEntry := widget.NewEntry()
		offsetEntry.SetPlaceHolder("e.g., +1.5 or -2.3 (seconds)")

		dialog.ShowCustomConfirm("Adjust SRT Timing", "Apply", "Cancel",
			container.NewVBox(
				widget.NewLabel("Enter timing offset in seconds:"),
				offsetEntry,
			),
			func(confirmed bool) {
				if !confirmed || offsetEntry.Text == "" {
					return
				}

				offset := offsetEntry.Text
				utilitiesResult.SetText(setLogMessage(LogInfo, "Adjusting SRT Timing", "Adjusting SRT timing with offset: "+offset+" seconds...\n"))

				go func() {
					// Create a backup of the original file
					backupPath := srtPath + ".bak"
					if err := copyFile(srtPath, backupPath); err != nil {
						fyne.Do(func() {
							utilitiesResult.SetText(utilitiesResult.Text + "\nError creating backup: " + err.Error())
						})
						return
					}

					// Read the SRT file
					content, err := os.ReadFile(srtPath)
					if err != nil {
						fyne.Do(func() {
							utilitiesResult.SetText(utilitiesResult.Text + "\nError reading SRT file: " + err.Error())
						})
						return
					}

					// Parse offset
					offsetFloat, err := strconv.ParseFloat(offset, 64)
					if err != nil {
						fyne.Do(func() {
							utilitiesResult.SetText(utilitiesResult.Text + "\nInvalid offset format: " + err.Error())
						})
						return
					}

					// Apply offset to timing
					adjustedContent := adjustSRTTiming(string(content), offsetFloat)

					// Write back to file
					if err := os.WriteFile(srtPath, []byte(adjustedContent), 0644); err != nil {
						fyne.Do(func() {
							utilitiesResult.SetText(utilitiesResult.Text + "\nError writing adjusted SRT file: " + err.Error())
						})
						return
					}

					fyne.Do(func() {
						utilitiesResult.SetText(setLogMessage(LogSuccess, "SRT Timing Adjusted", utilitiesResult.Text+"\nSRT timing adjusted successfully.\nOriginal backup saved to: "+backupPath))
					})
				}()
			},
			fyne.CurrentApp().Driver().AllWindows()[0],
		)
	})

	// Drag-and-drop setters: main.go wires these into the window-level drop
	// handler for this tab (the same pattern the other tabs use). They do what
	// the Select buttons do, minus the file dialog.
	setMkvFile := func(path string) {
		mkvFileLabel.SetText(path)
		utilitiesResult.SetText(setLogMessage(LogInfo, "MKV File Selected", "Selected MKV file: "+path))
	}
	setSrtFile := func(path string) {
		srtFileLabel.SetText(path)
		utilitiesResult.SetText(setLogMessage(LogInfo, "SRT File Selected", "Selected SRT file: "+path))
	}

	// Visual drop zones (FileDropArea) so the tab shows where to drop files,
	// like the Insert tab's rectangles. The window-level handler in main.go is
	// what actually receives the drop; these areas mirror the selection.
	mkvDropZone := NewFileDropArea(T("utilities.drop_mkv"), []string{".mkv"}, func(path string) {
		setMkvFile(path)
	})
	mkvDropZone.SetMinSize(fyne.NewSize(360, 50))

	srtDropZone := NewFileDropArea("Drop SRT File Here", []string{".srt"}, func(path string) {
		setSrtFile(path)
	})
	srtDropZone.SetMinSize(fyne.NewSize(360, 50))

	// Create layout for the Utilities tab
	mkvSection := container.NewVBox(
		widget.NewLabelWithStyle(T("utilities.title"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(selectMkvBtn, mkvFileLabel),
		container.NewHBox(mkvDropZone, layout.NewSpacer()),
		container.NewHBox(mkvInfoBtn, mkvExtractChaptersBtn),
	)

	srtSection := container.NewVBox(
		widget.NewLabelWithStyle("SRT Utilities", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(selectSrtBtn, srtFileLabel),
		container.NewHBox(srtDropZone, layout.NewSpacer()),
		container.NewHBox(srtFixEncodingBtn, srtFixTimingBtn),
	)

	utilitiesTabContent := container.NewVBox(
		mkvSection,
		widget.NewSeparator(),
		srtSection,
		widget.NewSeparator(),
		widget.NewLabel(T("utilities.results")),
		utilitiesResultScroll,
	)

	return utilitiesTabContent, setMkvFile, setSrtFile, mkvDropZone, srtDropZone
}

// Helper function to copy a file
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	return nil
}

// loadTracksForFile loads tracks for a specific MKV file (for batch processing)
func loadTracksForFile(mkvPath string) bool {
	cmd := NewMkvmergeCmd("-J", mkvPath)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}

	// Parse JSON output (simplified - just check if we have tracks)
	return len(output) > 0 && strings.Contains(string(output), "tracks")
}

// extractAllSubtitleTracks extracts all subtitle tracks from an MKV file (for batch processing)
func extractAllSubtitleTracks(mkvPath, outDir string) bool {
	// Get track info first
	cmd := NewMkvmergeCmd("-J", mkvPath)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}

	// Parse JSON to find subtitle tracks
	var mkvInfo struct {
		Tracks []struct {
			ID         int    `json:"id"`
			Type       string `json:"type"`
			Codec      string `json:"codec"`
			Properties struct {
				Language  string `json:"language"`
				TrackName string `json:"track_name"`
			} `json:"properties"`
		} `json:"tracks"`
	}

	err = json.Unmarshal(output, &mkvInfo)
	if err != nil {
		return false
	}

	// Extract subtitle tracks
	mkvBaseName := filepath.Base(mkvPath)
	mkvBaseName = strings.TrimSuffix(mkvBaseName, filepath.Ext(mkvBaseName))

	successCount := 0
	for _, track := range mkvInfo.Tracks {
		if track.Type == "subtitles" {
			// Determine file extension based on codec
			ext := CodecToExtension(track.Codec, false)

			lang := track.Properties.Language
			if lang == "" {
				lang = "und"
			}

			outFile := fmt.Sprintf("%s.track%d_%s.%s", mkvBaseName, track.ID, lang, ext)

			// Extract the track
			extractCmd := NewMkvextractCmd("tracks", mkvPath, fmt.Sprintf("%d:%s", track.ID, outFile))
			extractCmd.Dir = outDir

			_, err := extractCmd.CombinedOutput()
			if err == nil {
				successCount++
			}
		}
	}

	return successCount > 0
}

// Helper function to adjust SRT timing

// srtTimestampPairRe matches "00:00:00,000 --> 00:00:00,000".
var srtTimestampPairRe = regexp.MustCompile(`(\d{2}):(\d{2}):(\d{2}),(\d{3}) --> (\d{2}):(\d{2}):(\d{2}),(\d{3})`)

// shiftSRTTimestamp applies a millisecond offset to one timestamp pair, keeping
// both times at or above zero.
func shiftSRTTimestamp(match string, offsetMs int) string {
	parts := srtTimestampPairRe.FindStringSubmatch(match)
	if len(parts) != 9 {
		return match
	}

	times := make([]int, 8)
	for i, v := range parts[1:] {
		times[i], _ = strconv.Atoi(v)
	}

	startMs := times[0]*3600000 + times[1]*60000 + times[2]*1000 + times[3] + offsetMs
	endMs := times[4]*3600000 + times[5]*60000 + times[6]*1000 + times[7] + offsetMs
	if startMs < 0 {
		startMs = 0
	}
	if endMs < 0 {
		endMs = 0
	}

	return fmt.Sprintf("%02d:%02d:%02d,%03d --> %02d:%02d:%02d,%03d",
		startMs/3600000, (startMs/60000)%60, (startMs/1000)%60, startMs%1000,
		endMs/3600000, (endMs/60000)%60, (endMs/1000)%60, endMs%1000)
}

// adjustSRTTiming shifts every SRT timestamp by offsetSeconds.
func adjustSRTTiming(content string, offsetSeconds float64) string {
	offsetMs := int(offsetSeconds * 1000)
	lines := strings.Split(content, "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		// Most lines are text or an index; only a line with the arrow can hold a
		// timestamp pair, so skip the regex on everything else.
		if strings.Contains(line, "-->") {
			line = srtTimestampPairRe.ReplaceAllStringFunc(line, func(match string) string {
				return shiftSRTTimestamp(match, offsetMs)
			})
		}
		result = append(result, line)
	}
	return strings.Join(result, "\n")
}

// Log types for styling the output
const (
	LogInfo    = "INFO"
	LogSuccess = "SUCCESS"
	LogError   = "ERROR"
	LogExtract = "EXTRACT"
	LogConvert = "CONVERT"
)
