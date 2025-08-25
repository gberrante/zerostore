package s3

import (
	"fmt"
	"log"
	"net/http"
	"node/index"
	"node/util"
	"time"
)

func HeadBucket(w http.ResponseWriter, r *http.Request, bucket string) {
	pts, err := index.GetIndexPointsWithLocation(bucket)
	if err != nil {
		log.Printf("Error getting file list for bucket %s: %s", bucket, err)
		RespondWithErrorXML(w, bucket, "", "error getting file list", http.StatusInternalServerError)
		return
	}

	if len(pts) == 0 {
		log.Printf("Bucket %s does not exist", bucket)
		RespondWithErrorXML(w, bucket, "", "bucket does not exist", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func HeadObject(w http.ResponseWriter, r *http.Request, key, bucket string) {
	fileId := util.HashBucketKey(bucket, key)
	point, err := index.GetIndexPoint(fileId)
	if err != nil {
		log.Printf("Error getting index point for %s in bucket %s: %s", key, bucket, err)
		RespondWithErrorXML(w, bucket, key, "error getting file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("ETag", `"`+point.FileHash+`"`)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", point.FileSize))
	w.Header().Set("Last-Modified", time.Unix(point.Timestamp, 0).Format(http.TimeFormat))
	w.Header().Set("Content-Type", point.FileType)
	w.Header().Set("x-amz-storage-class", "STANDARD")
	if point.ExpiresAt > 0 {
		w.Header().Set("x-amz-meta-expiration", time.Unix(point.ExpiresAt, 0).Format(time.RFC3339))
	}
	w.Header().Set("x-amz-meta-lastaccess", time.Unix(point.LastAccess, 0).Format(time.RFC3339))

	w.WriteHeader(http.StatusOK)
}
