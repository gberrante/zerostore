package s3

import (
	"log"
	"net/http"
	"node/index"
	"time"
)

type Bucket struct {
	Name         string `xml:"Name"`
	CreationDate string `xml:"CreationDate"`
}

type Owner struct {
	ID          string `xml:"ID"`
	DisplayName string `xml:"DisplayName"`
}

type ListBuckets struct {
	XMLName struct{} `xml:"ListAllMyBucketsResult"`
	Owner   Owner    `xml:"Owner"`
	Buckets []Bucket `xml:"Buckets>Bucket"`
}

func CreateBucket(w http.ResponseWriter, bucket string) {
	w.WriteHeader(http.StatusOK)
}

func DeleteBucket(w http.ResponseWriter, r *http.Request, bucket string) {

	pts, err := index.GetIndexPointsWithLocation(bucket)
	if err != nil {
		log.Printf("Error deleting bucket %s: %s", bucket, err)
		RespondWithErrorXML(w, bucket, "", "failed to retrieve file list", http.StatusInternalServerError)
		return
	}

	if len(pts) == 0 {
		w.WriteHeader(http.StatusNoContent)
	} else {
		w.WriteHeader(http.StatusConflict)
	}
}

func ListAllBuckets(w http.ResponseWriter, r *http.Request) {
	locations, err := index.GetUniqueLocations()
	if err != nil {
		log.Printf("Error retrieving bucket list: %s", err)
		RespondWithErrorXML(w, "", "", "Failed to retrieve bucket list", http.StatusInternalServerError)
		return
	}

	// Generate XML response
	response := ListBuckets{
		Owner: Owner{
			ID:          "zerostore", // Replace with actual owner ID
			DisplayName: "zerostore", // Replace with actual owner display name
		},
		Buckets: make([]Bucket, len(locations)),
	}
	for i, loc := range locations {
		response.Buckets[i] = Bucket{
			Name:         loc,
			CreationDate: time.Now().Format(time.RFC3339),
		}
	}

	// Write XML response
	RespondWithXML(w, response, http.StatusOK)
}
