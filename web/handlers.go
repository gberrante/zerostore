package web

import (
	"log"
	"net/http"
	"node/web/s3"
	"strings"
)

func MainS3Handler(w http.ResponseWriter, r *http.Request) {
	bucket := ""
	key := ""

	// Extract bucket and key from the request URL path
	if r.URL.Path != "/" {
		// Split the path into parts
		parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/"), "/", 2)
		if len(parts) > 0 {
			bucket = parts[0]
		}
		if len(parts) > 1 {
			key = parts[1]
		}
	}

	// Handle the request based on the HTTP method
	switch r.Method {
	case http.MethodGet:
		HandleGet(w, r, key, bucket)
	case http.MethodHead:
		HandleHead(w, r, key, bucket)
	case http.MethodPost:
		//TODO: Implement multipart upload handling
		//HandlePost(w, r, key, bucket)
	case http.MethodPut:
		HandlePut(w, r, key, bucket)
	case http.MethodDelete:
		HandleDelete(w, r, key, bucket)
	default:
		s3.RespondWithErrorXML(w, bucket, key, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
}

func HandleGet(w http.ResponseWriter, r *http.Request, key, bucket string) {

	if bucket == "" {
		s3.ListAllBuckets(w, r)
		return
	}

	if key == "" {
		s3.ListObjects(w, r, bucket)
		return
	}

	s3.GetObject(w, r, key, bucket)
}

func HandleHead(w http.ResponseWriter, r *http.Request, key, bucket string) {
	if bucket == "" {
		log.Printf("Missing parameter bucket")
		s3.RespondWithErrorXML(w, bucket, "", "Bucket name is required for HEAD requests", http.StatusBadRequest)
		return
	}

	if key == "" {
		s3.HeadBucket(w, r, bucket)
		return
	}

	s3.HeadObject(w, r, key, bucket)
}

func HandlePut(w http.ResponseWriter, r *http.Request, key, bucket string) {
	if bucket == "" {
		log.Printf("Missing parameter bucket")
		s3.RespondWithErrorXML(w, bucket, "", "Bucket name is required for PUT requests", http.StatusBadRequest)
		return
	}

	if key == "" {
		s3.CreateBucket(w, bucket)
		return
	}

	s3.PutObject(w, r, key, bucket)
}

func HandleDelete(w http.ResponseWriter, r *http.Request, key, bucket string) {
	if bucket == "" {
		log.Printf("Missing parameter bucket")
		s3.RespondWithErrorXML(w, bucket, "", "Bucket name is required for DELETE requests", http.StatusBadRequest)
		return
	}

	if key == "" {
		s3.DeleteBucket(w, r, bucket)
		return
	}

	s3.DeleteObject(w, r, key, bucket)
}

func HandlePost(w http.ResponseWriter, r *http.Request, key, bucket string) {
	log.Printf("POST request received for bucket %s and key %s", bucket, key)
	s3.RespondWithErrorXML(w, bucket, key, "POST requests are not supported", http.StatusNotImplemented)
}
