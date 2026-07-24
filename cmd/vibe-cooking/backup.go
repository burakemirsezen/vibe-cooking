package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func writeBackup(root, destination string) (returnErr error) {
	rootAbsolute, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve data directory: %w", err)
	}
	rootCanonical, err := filepath.EvalSymlinks(rootAbsolute)
	if err != nil {
		return fmt.Errorf("canonicalize data directory: %w", err)
	}
	rootInfo, err := os.Stat(rootCanonical)
	if err != nil {
		return fmt.Errorf("inspect data directory: %w", err)
	}
	if !rootInfo.IsDir() {
		return errors.New("data directory is not a directory")
	}
	destinationAbsolute, err := filepath.Abs(destination)
	if err != nil {
		return fmt.Errorf("resolve backup destination: %w", err)
	}
	destinationParent, err := filepath.EvalSymlinks(filepath.Dir(destinationAbsolute))
	if err != nil {
		return fmt.Errorf("canonicalize backup destination parent: %w", err)
	}
	destinationCanonical := filepath.Join(destinationParent, filepath.Base(destinationAbsolute))
	if relative, err := filepath.Rel(rootCanonical, destinationCanonical); err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return errors.New("backup destination must be outside the data directory")
	}

	parent, err := os.Open(destinationParent)
	if err != nil {
		return fmt.Errorf("open backup destination parent: %w", err)
	}
	defer parent.Close()
	output, err := os.OpenFile(destinationCanonical, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create backup without overwriting: %w", err)
	}
	outputInfo, err := output.Stat()
	if err != nil || !outputInfo.Mode().IsRegular() {
		output.Close()
		_ = os.Remove(destinationCanonical)
		if err != nil {
			return fmt.Errorf("inspect backup output: %w", err)
		}
		return errors.New("backup output is not a regular file")
	}
	defer func() {
		if output != nil {
			if closeErr := output.Close(); returnErr == nil && closeErr != nil {
				returnErr = fmt.Errorf("close backup: %w", closeErr)
			}
		}
		if returnErr != nil {
			_ = os.Remove(destinationCanonical)
		}
	}()

	archive := zip.NewWriter(output)
	err = filepath.WalkDir(rootCanonical, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if filePath == rootCanonical {
			return nil
		}
		relative, err := filepath.Rel(rootCanonical, filePath)
		if err != nil {
			return err
		}
		if entry.IsDir() && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || entry.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("backup source is not a regular file: %s", relative)
		}
		if os.SameFile(info, outputInfo) {
			return nil
		}
		source, err := os.Open(filePath)
		if err != nil {
			return err
		}
		openedInfo, err := source.Stat()
		if err != nil || !openedInfo.Mode().IsRegular() || !os.SameFile(info, openedInfo) {
			source.Close()
			if err != nil {
				return err
			}
			return fmt.Errorf("backup source changed while opening: %s", relative)
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			source.Close()
			return err
		}
		header.Name = filepath.ToSlash(relative)
		header.Method = zip.Deflate
		writer, err := archive.CreateHeader(header)
		if err != nil {
			source.Close()
			return err
		}
		_, copyErr := io.Copy(writer, source)
		closeErr := source.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		_ = archive.Close()
		return fmt.Errorf("build backup: %w", err)
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("finish backup: %w", err)
	}
	if err := output.Sync(); err != nil {
		return fmt.Errorf("sync backup: %w", err)
	}
	if err := output.Close(); err != nil {
		return fmt.Errorf("close backup: %w", err)
	}
	output = nil
	if err := parent.Sync(); err != nil {
		return fmt.Errorf("sync backup destination parent: %w", err)
	}
	return nil
}
