package index

import (
	"log"
	"node/setting"
	sqldb "node/sql"
	"path/filepath"
	"sync"
)

var IndexDB = sqldb.Store{}
var bufferSize = 100
var IndexChannel = make(chan IndexPoint, bufferSize)

var CREATE_INDEX_TABLE = `CREATE TABLE IF NOT EXISTS db_index (
	fileid TEXT PRIMARY KEY,
	filebucket TEXT,
	filename TEXT,
	filesize INTEGER,
	filetype TEXT,
	timestamp INTEGER,
	expires_at INTEGER,
	last_access INTEGER,
	storage_volume TEXT,
	file_hash TEXT
)`
var INSERT_INDEX_POINT = `INSERT OR REPLACE INTO db_index (
		fileid,filebucket,filename,
		filesize,filetype,timestamp,
		expires_at,last_access,storage_volume,
		file_hash
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
var SELECT_FILE = `SELECT * FROM db_index WHERE fileid = ?`
var SELECT_FILES = `SELECT * FROM db_index WHERE filebucket = ?`
var SELECT_BUCKETS = `SELECT DISTINCT filebucket FROM db_index`
var DELETE_FILE = `DELETE FROM db_index WHERE fileid = ?`
var UPDATE_LAST_ACCESS = `UPDATE db_index SET last_access = ? WHERE fileid = ?`

// var UPDATE_EXPIRATION = `UPDATE db_index SET expires_at = ? WHERE fileid = ?`

type IndexPoint struct {
	FileID        string `json:"fileid"`         // File ID (immutable)
	FileBucket    string `json:"file_bucket"`    // File bucket (immutable)
	FileName      string `json:"filename"`       // File name (immutable)
	FileSize      int64  `json:"filesize"`       // File size (immutable)
	FileType      string `json:"filetype"`       // File type (immutable)
	Timestamp     int64  `json:"timestamp"`      // Timestamp (immutable)
	ExpiresAt     int64  `json:"expires_at"`     // Expiration timestamp (mutable)
	LastAccess    int64  `json:"last_access"`    // Last access timestamp (mutable)
	StorageVolume string `json:"storage_volume"` // Storage volume (immutable)
	FileHash      string `json:"file_hash"`      // File hash (immutable)
}

func Init() (func() error, error) {
	closeFunc, err := IndexDB.Open(filepath.Join(setting.DB_PATH, "index.db"))
	if err != nil {
		return nil, err
	}

	//create events table
	_, err = IndexDB.Exec(CREATE_INDEX_TABLE)
	if err != nil {
		return nil, err
	}

	return closeFunc, nil
}

func Worker(wg *sync.WaitGroup) {
	defer wg.Done()

	log.Println("Starting index worker")
	defer log.Println("Index worker stopped")

	for point := range IndexChannel {
		_, err := IndexDB.Exec(INSERT_INDEX_POINT,
			point.FileID,
			point.FileBucket,
			point.FileName,
			point.FileSize,
			point.FileType,
			point.Timestamp,
			point.ExpiresAt,
			point.LastAccess,
			point.StorageVolume,
			point.FileHash,
		)
		if err != nil {
			log.Println("Error inserting index point:", err)
			continue
		}
	}
}

func IndexAdd(fileid, subpath, fileName string, fileSize int64, fileType string, timestamp int64, expiresAt int64, lastAccess int64, storageVolume string, fileHash string) {
	IndexChannel <- IndexPoint{
		FileID:        fileid,
		FileBucket:    subpath,
		FileName:      fileName,
		FileSize:      fileSize,
		FileType:      fileType,
		Timestamp:     timestamp,
		ExpiresAt:     expiresAt,
		LastAccess:    lastAccess,
		StorageVolume: storageVolume,
		FileHash:      fileHash,
	}
}

func GetIndexPoint(fileID string) (IndexPoint, error) {
	var point IndexPoint
	rows, err := IndexDB.Query(SELECT_FILE, fileID)
	if err != nil {
		return point, err
	}
	defer rows.Close()

	if rows.Next() {
		err := rows.Scan(
			&point.FileID,
			&point.FileBucket,
			&point.FileName,
			&point.FileSize,
			&point.FileType,
			&point.Timestamp,
			&point.ExpiresAt,
			&point.LastAccess,
			&point.StorageVolume,
			&point.FileHash,
		)
		return point, err
	}
	return point, nil // No point found
}

func GetIndexPointsWithLocation(bucket string) ([]IndexPoint, error) {
	rows, err := IndexDB.Query(SELECT_FILES, bucket)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var points = make([]IndexPoint, 0)
	for rows.Next() {
		var point IndexPoint
		err := rows.Scan(
			&point.FileID,
			&point.FileBucket,
			&point.FileName,
			&point.FileSize,
			&point.FileType,
			&point.Timestamp,
			&point.ExpiresAt,
			&point.LastAccess,
			&point.StorageVolume,
			&point.FileHash,
		)
		if err != nil {
			return nil, err
		}
		points = append(points, point)
	}

	return points, nil
}

func GetUniqueLocations() ([]string, error) {
	rows, err := IndexDB.Query(SELECT_BUCKETS)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locations []string
	for rows.Next() {
		var location string
		err := rows.Scan(&location)
		if err != nil {
			return nil, err
		}
		locations = append(locations, location)
	}
	return locations, nil
}

func RemoveFileIdPoint(fileID string) error {
	_, err := IndexDB.Exec(DELETE_FILE, fileID)
	if err != nil {
		return err
	}
	return nil
}

func EditLastAccess(fileID string, lastAccess int64) error {
	_, err := IndexDB.Exec(UPDATE_LAST_ACCESS, lastAccess, fileID)
	if err != nil {
		return err
	}
	return nil
}

// func EditExpiration(fileID string, expiresAt int64) error {
// 	_, err := IndexDB.Exec(UPDATE_EXPIRATION, expiresAt, fileID)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }
