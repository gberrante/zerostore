// Settings package is used to store and retrieve the settings of the application
package setting

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
)

// Settings variables
var (
	PORT             = os.Getenv("PORT")            // PORT of the server
	UI_PORT          = os.Getenv("UI_PORT")         // UI_PORT of the UI server
	API_PORT         = os.Getenv("API_PORT")        // API_PORT of the API server
	DB_PATH          = os.Getenv("DB_PATH")         // DB_PATH of the database
	_MAX_UPLOAD_SIZE = os.Getenv("MAX_UPLOAD_SIZE") // MAX_UPLOAD_SIZE is the maximum upload size for each upload request in GB
	_MIN_SPEED       = os.Getenv("MIN_SPEED")       // MIN_SPEED is the minimum speed value used to calculate request timeout in Bps

	MAX_UPLOAD_SIZE int64 // MAX_UPLOAD_SIZE is the maximum upload size for each upload request in GB
	MIN_SPEED       int   // MIN_SPEED is the minimum speed value used to calculate request timeout in Bps

	VolumesFile string // VolumesFile is the path to the volumes file
)

// Init initializes the settings of the application
func Init() {

	if PORT == "" {
		fmt.Println("PORT environment variable not set, reading from command line arguments")
		flag.StringVar(&PORT, "port", ":3000", "port to listen on")
	}

	if UI_PORT == "" {
		fmt.Println("UI_PORT environment variable not set, reading from command line arguments")
		flag.StringVar(&UI_PORT, "ui-port", ":3001", "UI port to listen on")
	}

	if API_PORT == "" {
		fmt.Println("API_PORT environment variable not set, reading from command line arguments")
		flag.StringVar(&API_PORT, "api-port", ":3002", "API port to listen on")
	}

	if DB_PATH == "" {
		fmt.Println("DB_PATH environment variable not set, reading from command line arguments")
		flag.StringVar(&DB_PATH, "db-path", "./test/idx1", "path to the database")
	}

	if _MAX_UPLOAD_SIZE == "" {
		fmt.Println("MAX_UPLOAD_SIZE environment variable not set, reading from command line arguments")
		flag.Int64Var(&MAX_UPLOAD_SIZE, "max-upload-size", 5, "maximum upload size in GB")
	} else {
		var err error
		MAX_UPLOAD_SIZE, err = strconv.ParseInt(_MAX_UPLOAD_SIZE, 10, 64)
		if err != nil {
			log.Fatalf("Invalid MAX_UPLOAD_SIZE: %s", _MAX_UPLOAD_SIZE)
		}
	}

	if _MIN_SPEED == "" {
		fmt.Println("MIN_SPEED environment variable not set, reading from command line arguments")
		flag.IntVar(&MIN_SPEED, "min-speed", 64*1024, "minimum connection speed in Bps (default 64KB/s)")
	}

	flag.Parse()

	// Check if the database path exists
	if _, err := os.Stat(DB_PATH); os.IsNotExist(err) {
		log.Fatalf("Database path %s does not exist\n", DB_PATH)
	}

	// Check if the volumes file exists in DB_PATH
	volumesFile := filepath.Join(DB_PATH, "volumes.json")
	if _, err := os.Stat(volumesFile); os.IsNotExist(err) {
		// If the file does not exist, create it with default values []
		log.Printf("Volumes file %s does not exist, creating with default values", volumesFile)
		file, err := os.Create(volumesFile)
		if err != nil {
			log.Fatalf("Failed to create volumes file: %s", err)
		}
		defer file.Close()

		_, err = file.WriteString("[]")
		if err != nil {
			log.Fatalf("Failed to write to volumes file: %s", err)
		}
	}

	VolumesFile = volumesFile

}
