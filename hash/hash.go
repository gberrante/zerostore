package hash

import (
	"encoding/json"
	"fmt"
	"log"
	"node/setting"
	"os"
)

type Volume struct {
	Path    string `json:"path"`
	MaxSize int64  `json:"max_size"` //in MB
}

var (
	HashRing *Ring
)

// GetNode returns the node assigned for the given id
// Returns the node string and true if found, or false if no node found.
func GetNode(id string, size int64) (string, error) {
	return HashRing.GetNode(id, size)
}

// InitNodes initializes the consistent hash ring with volumes from settings.
// It is safe to call multiple times; it replaces the existing ring.
func InitNodes() error {

	//read settings.VolumesFile
	file, err := os.ReadFile(setting.VolumesFile)
	if err != nil {
		return fmt.Errorf("failed to read volumes file: %v", err)
	}

	var volumes []Volume
	if err := json.Unmarshal(file, &volumes); err != nil {
		return fmt.Errorf("failed to parse volumes file: %v", err)
	}

	if len(volumes) == 0 {
		return fmt.Errorf("no volumes configured")
	}

	// Check if all volumes exist
	for _, volume := range volumes {
		if _, err := os.Stat(volume.Path); os.IsNotExist(err) {
			return fmt.Errorf("volume path %s does not exist", volume.Path)
		}
	}

	HashRing, err = NewRing(volumes, 100)
	if err != nil {
		return fmt.Errorf("failed to create hash ring: %v", err)
	}

	log.Printf("Initialized hash ring with %d nodes", len(volumes))
	return nil
}
