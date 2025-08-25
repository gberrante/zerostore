package s3

import (
	"log"
	"net/http"
	"node/operator"
	"node/queue"
	"node/util"
)

func DeleteObject(w http.ResponseWriter, r *http.Request, key, bucket string) {
	fileId := util.HashBucketKey(bucket, key)

	if err := operator.Delete(fileId); err != nil && err.Error() != "file does not exist" {
		log.Printf("Error deleting object %s from bucket %s: %s", key, bucket, err)
		RespondWithErrorXML(w, bucket, key, "Failed to delete file", http.StatusInternalServerError)
		return
	}

	err := queue.Remove(bucket, key)
	if err != nil {
		log.Printf("Error removing object %s from bucket %s: %s", key, bucket, err)
	}

	w.WriteHeader(http.StatusNoContent)
}
