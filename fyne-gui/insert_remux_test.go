package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeRemuxFile creates path with content, making parent directories as needed.
func writeRemuxFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestFinalizeRemuxReplacesOriginalInPlace(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "movie.mkv")
	tmpDir := filepath.Join(root, ".subtitle-forge-111")
	remux := filepath.Join(tmpDir, "remux.mkv")
	output := filepath.Join(root, "movie_with_subtitles.mkv")

	writeRemuxFile(t, original, "original video")
	writeRemuxFile(t, remux, "remuxed video")

	if err := finalizeRemux(tmpDir, remux, original, output, original, true); err != nil {
		t.Fatalf("finalizeRemux: %v", err)
	}

	got, err := os.ReadFile(original)
	if err != nil {
		t.Fatalf("original no longer exists: %v", err)
	}
	if string(got) != "remuxed video" {
		t.Errorf("original holds %q, want the remuxed content", got)
	}
	if _, err := os.Stat(tmpDir); !os.IsNotExist(err) {
		t.Errorf("temp dir should be removed after a successful move: %v", err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Errorf("derived output should not be written in in-place mode: %v", err)
	}
}

// A destination that cannot be written to - a read-only directory on POSIX, a
// file held open by another process on Windows - must not take the original
// video with it. The remuxed file is kept under the derived name instead.
func TestFinalizeRemuxKeepsRemuxWhenInPlaceSwapFails(t *testing.T) {
	root := t.TempDir()
	locked := filepath.Join(root, "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatalf("mkdir locked: %v", err)
	}
	defer os.Chmod(locked, 0o755)

	// chmod 0555 only denies writes for unprivileged users; as root the
	// directory stays writable and the test would pass for the wrong reason.
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory write permissions")
	}

	original := filepath.Join(root, "movie.mkv")
	tmpDir := filepath.Join(root, ".subtitle-forge-222")
	remux := filepath.Join(tmpDir, "remux.mkv")
	output := filepath.Join(root, "movie_with_subtitles.mkv")
	target := filepath.Join(locked, "movie.mkv")

	writeRemuxFile(t, original, "original video")
	writeRemuxFile(t, remux, "remuxed video")
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatalf("chmod locked: %v", err)
	}

	err := finalizeRemux(tmpDir, remux, target, output, original, true)
	if err == nil {
		t.Fatal("expected an error when the destination directory is not writable")
	}
	if !strings.Contains(err.Error(), output) {
		t.Errorf("error should name the kept file %s, got: %v", output, err)
	}

	got, err := os.ReadFile(original)
	if err != nil {
		t.Fatalf("original was removed by the failed swap: %v", err)
	}
	if string(got) != "original video" {
		t.Errorf("original holds %q, want it untouched", got)
	}

	gotRemux, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("remuxed file was not kept at %s: %v", output, err)
	}
	if string(gotRemux) != "remuxed video" {
		t.Errorf("kept file holds %q, want the remuxed content", gotRemux)
	}
	if _, err := os.Stat(tmpDir); !os.IsNotExist(err) {
		t.Errorf("temp dir should be gone after the fallback move: %v", err)
	}
}

// When even the fallback move fails, the temp folder is left behind and named in
// the error so the result can still be recovered by hand.
func TestFinalizeRemuxKeepsTempDirWhenEveryMoveFails(t *testing.T) {
	root := t.TempDir()
	tmpDir := filepath.Join(root, ".subtitle-forge-333")
	remux := filepath.Join(tmpDir, "remux.mkv")
	writeRemuxFile(t, remux, "remuxed video")

	missing := filepath.Join(root, "no-such-dir", "movie.mkv")
	err := finalizeRemux(tmpDir, remux, missing, missing, filepath.Join(root, "movie.mkv"), false)
	if err == nil {
		t.Fatal("expected an error when the destination directory does not exist")
	}
	if !strings.Contains(err.Error(), remux) {
		t.Errorf("error should name %s, got: %v", remux, err)
	}
	if _, err := os.Stat(remux); err != nil {
		t.Errorf("remuxed file should still be at %s: %v", remux, err)
	}
	if _, err := os.Stat(tmpDir); err != nil {
		t.Errorf("temp dir should still be at %s: %v", tmpDir, err)
	}
}

func TestFinalizeRemuxDerivedName(t *testing.T) {
	root := t.TempDir()
	tmpDir := filepath.Join(root, ".subtitle-forge-444")
	remux := filepath.Join(tmpDir, "remux.mkv")
	output := filepath.Join(root, "movie_with_subtitles.mkv")
	writeRemuxFile(t, remux, "remuxed video")

	if err := finalizeRemux(tmpDir, remux, output, output, filepath.Join(root, "movie.mkv"), false); err != nil {
		t.Fatalf("finalizeRemux: %v", err)
	}

	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if string(got) != "remuxed video" {
		t.Errorf("output holds %q, want the remuxed content", got)
	}
	if _, err := os.Stat(tmpDir); !os.IsNotExist(err) {
		t.Errorf("temp dir should be removed after a successful move: %v", err)
	}
}

func TestSweepStaleRemuxDirs(t *testing.T) {
	root := t.TempDir()
	stale := filepath.Join(root, ".subtitle-forge-111")
	fresh := filepath.Join(root, ".subtitle-forge-222")
	movie := filepath.Join(root, "movie.mkv")

	writeRemuxFile(t, filepath.Join(stale, "remux.mkv"), "old remux")
	writeRemuxFile(t, filepath.Join(fresh, "remux.mkv"), "new remux")
	writeRemuxFile(t, movie, "video")

	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	sweepStaleRemuxDirs(root, time.Hour)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale folder should be removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(fresh, "remux.mkv")); err != nil {
		t.Errorf("fresh folder should be kept: %v", err)
	}
	if _, err := os.Stat(movie); err != nil {
		t.Errorf("unrelated file should be kept: %v", err)
	}
}

func TestSweepStaleRemuxDirsIgnoresMissingDir(t *testing.T) {
	sweepStaleRemuxDirs(filepath.Join(t.TempDir(), "nope"), time.Hour)
}
