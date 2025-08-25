package operator

import (
	"fmt"
	"node/index"
	"os"
	"path/filepath"
)

func Delete(fileId string) error {

	// Get index point for the file ID
	point, err := index.GetIndexPoint(fileId)
	if err != nil {
		return fmt.Errorf("get index point error: %w", err)
	}

	filePath := filepath.Join(point.StorageVolume, point.FileBucket, point.FileName)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("file does not exist")
	}

	// Remove the file from the storage
	err = os.Remove(filePath)
	if err != nil {
		return fmt.Errorf("remove file error: %w", err)
	}

	// Remove file location if it is empty
	locationPath := filepath.Join(point.StorageVolume, point.FileBucket)
	files, err := os.ReadDir(locationPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("read directory error: %w", err)
		} else {
			// Directory does not exist, nothing to remove
			return nil
		}
	}
	if len(files) == 0 {
		// If the directory is empty, remove it
		if err := os.Remove(locationPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove empty directory error: %w", err)
		}
	}

	// Remove the file ID point from the index
	err = index.RemoveFileIdPoint(fileId)
	if err != nil {
		return fmt.Errorf("remove file ID point error: %w", err)
	}

	return nil
}
