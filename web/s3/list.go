package s3

import (
	"fmt"
	"log"
	"net/http"
	"node/index"
	"time"
)

type Content struct {
	Key          string `xml:"Key"`
	LastModified string `xml:"LastModified"`
	ETag         string `xml:"ETag"`
	Size         int64  `xml:"Size"`
	StorageClass string `xml:"StorageClass"`
}

type ListBucketObjects struct {
	XMLName struct{}  `xml:"ListBucketResult"`
	Name    string    `xml:"Name"`
	Content []Content `xml:"Contents"`
}

func ListObjects(w http.ResponseWriter, r *http.Request, bucket string) {
	pts, err := index.GetIndexPointsWithLocation(bucket)
	if err != nil {
		log.Printf("Error retrieving objects for bucket %s: %s", bucket, err)
		RespondWithErrorXML(w, bucket, "", "Error retrieving objects", http.StatusInternalServerError)
		return
	}

	var contents []Content
	for _, pt := range pts {
		contents = append(contents, Content{
			Key:          pt.FileName,
			LastModified: time.Unix(pt.Timestamp, 0).Format(time.RFC3339),
			ETag:         fmt.Sprintf("\"%s\"", pt.FileHash),
			Size:         pt.FileSize,
			StorageClass: "STANDARD",
		})
	}

	response := ListBucketObjects{
		Name:    bucket,
		Content: contents,
	}

	RespondWithXML(w, response, http.StatusOK)
}
