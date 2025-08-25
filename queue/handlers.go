package queue

import (
	"encoding/json"
	"net/http"
)

func QueuePush(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")
	key := r.URL.Query().Get("key")

	if bucket == "" || key == "" {
		http.Error(w, "Missing bucket or key parameter", http.StatusBadRequest)
		return
	}

	Push(bucket, key)
	w.WriteHeader(http.StatusAccepted)
}

func QueuePop(w http.ResponseWriter, r *http.Request) {
	var point QueuePoint
	var err error

	bucket := r.URL.Query().Get("bucket")
	if bucket == "" {
		point, err = Pop()
	} else {
		point, err = PopBucket(bucket)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if point == (QueuePoint{}) {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(point)
}

func QueuePeek(w http.ResponseWriter, r *http.Request) {
	var points []QueuePoint
	var err error

	bucket := r.URL.Query().Get("bucket")
	if bucket == "" {
		points, err = Peek()
	} else {
		points, err = PeekBucket(bucket)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(points) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(points)
}
