package s3

import (
	"log"
	"net/http"
	"node/hash"
	"node/operator"
	"node/queue"
	"node/setting"
	"node/util"
	"strconv"
	"sync"
)

var (
	UploadMap = sync.Map{} // map[fileId]struct{}
)

func PutObject(w http.ResponseWriter, r *http.Request, key, bucket string) {
	r.Body = http.MaxBytesReader(w, r.Body, setting.MAX_UPLOAD_SIZE*1024*1024*1024)
	defer r.Body.Close()

	bodyLen := r.ContentLength
	if bodyLen <= 0 || bodyLen > setting.MAX_UPLOAD_SIZE*1024*1024*1024 {
		log.Printf("Invalid content length: %d", bodyLen)
		RespondWithErrorXML(w, bucket, key, "invalid content length", http.StatusBadRequest)
		return
	}

	fileId := util.HashBucketKey(bucket, key)
	basepath, err := hash.GetNode(fileId, bodyLen)
	if err != nil {
		log.Printf("Error getting storage volume for %s in bucket %s: %s", key, bucket, err)
		RespondWithErrorXML(w, bucket, key, "failed to get storage volume", http.StatusInsufficientStorage)
		return
	}

	_, ok := UploadMap.Load(fileId)
	if ok {
		log.Printf("Upload already in progress for %s in bucket %s", key, bucket)
		RespondWithErrorXML(w, bucket, key, "upload already in progress", http.StatusConflict)
		return
	}
	UploadMap.Store(fileId, struct{}{})
	defer func() {
		UploadMap.Delete(fileId)
	}()

	//get header x-amz-meta-expiration
	expirationString := r.Header.Get("x-amz-meta-expiration")
	var expiration int64 = 0
	if expirationString != "" {
		var err error
		expiration, err = strconv.ParseInt(expirationString, 10, 64)
		if err != nil {
			log.Printf("Error parsing x-amz-meta-expiration header for %s in bucket %s: %s", key, bucket, err)
			RespondWithErrorXML(w, bucket, key, "failed to parse x-amz-meta-expiration header", http.StatusBadRequest)
			return
		}
	}

	fileHash, err := operator.Add(fileId, basepath, bucket, key, r.Body, expiration)
	if err != nil {
		log.Printf("Error adding file %s to bucket %s: %s", key, bucket, err)
		RespondWithErrorXML(w, bucket, key, "failed to add file", http.StatusInternalServerError)
		return
	}

	queue.Push(bucket, key)

	w.Header().Set("ETag", `"`+fileHash+`"`)
	w.WriteHeader(http.StatusOK)

}
