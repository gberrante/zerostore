package s3

import (
	"fmt"
	"log"
	"net/http"
	"node/index"
	"node/util"
	"os"
	"path/filepath"
	"time"
)

func GetObject(w http.ResponseWriter, r *http.Request, key, bucket string) {

	fileId := util.HashBucketKey(bucket, key)
	err := index.EditLastAccess(fileId, time.Now().Unix())
	if err != nil {
		log.Printf("Error updating last access time for %s in bucket %s: %s", key, bucket, err)
		RespondWithErrorXML(w, bucket, key, "Failed to update last access time", http.StatusInternalServerError)
		return
	}

	point, err := index.GetIndexPoint(fileId)
	if err != nil {
		log.Printf("Error getting index point for %s in bucket %s: %s", key, bucket, err)
		RespondWithErrorXML(w, bucket, key, "failed to get file info", http.StatusInternalServerError)
		return
	}
	ServeSingleFile(point, w, r)
}

func ServeSingleFile(point index.IndexPoint, w http.ResponseWriter, r *http.Request) {
	filename := filepath.Join(point.StorageVolume, point.FileBucket, point.FileName)
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		log.Printf("Error serving file %s from bucket %s: %s", point.FileName, point.FileBucket, err)
		RespondWithErrorXML(w, point.FileBucket, point.FileName, "file does not exist", http.StatusNotFound)
		return
	}

	w.Header().Set("ETag", fmt.Sprintf("\"%s\"", point.FileHash))
	w.Header().Set("Last-Modified", time.Unix(point.Timestamp, 0).UTC().Format(http.TimeFormat))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", point.FileSize))
	http.ServeFile(w, r, filename)

}
