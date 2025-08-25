package queue

import (
	"log"
	"node/setting"
	sqldb "node/sql"
	"path/filepath"
	"sync"
	"time"
)

var queueDB = sqldb.Store{}
var queueMutex sync.Mutex
var bufferSize = 100

type QueuePoint struct {
	Timestamp int64  `json:"timestamp"`
	Bucket    string `json:"bucket"`
	Key       string `json:"key"`
}

var QueueChannel = make(chan QueuePoint, bufferSize)

var INSERT_QUEUE_EVENT = `INSERT INTO queue_events (timestamp, bucket, key) VALUES (?, ?, ?)`
var SELECT_FIRST_EVENT = "SELECT timestamp, bucket, `key` FROM queue_events ORDER BY timestamp ASC LIMIT 1"
var SELECT_FIRST_EVENT_FROM_BUCKET = "SELECT timestamp, bucket, `key` FROM queue_events WHERE bucket = ? ORDER BY timestamp ASC LIMIT 1"
var DELETE_QUEUE_EVENT_BY_TIMESTAMP = "DELETE FROM queue_events WHERE timestamp = ?"
var SELECT_ALL_EVENTS = "SELECT timestamp, bucket, `key` FROM queue_events ORDER BY timestamp ASC"
var SELECT_ALL_EVENTS_FROM_BUCKET = "SELECT timestamp, bucket, `key` FROM queue_events WHERE bucket = ? ORDER BY timestamp ASC"
var DELETE_QUEUE_BY_BUCKET_KEY = "DELETE FROM queue_events WHERE bucket = ? AND `key` = ?"

func Init() (func() error, error) {
	closeFunc, err := queueDB.Open(filepath.Join(setting.DB_PATH, "queue.db"))
	if err != nil {
		return nil, err
	}

	//create events table
	_, err = queueDB.Exec(`CREATE TABLE IF NOT EXISTS queue_events (
		timestamp INTEGER PRIMARY KEY,
		bucket TEXT,
		key TEXT
		)`)
	if err != nil {
		return nil, err
	}

	return closeFunc, nil
}

func Worker(wg *sync.WaitGroup) {
	defer wg.Done()

	log.Println("Starting queue worker")
	defer log.Println("Queue worker stopped")

	for point := range QueueChannel {
		_, err := queueDB.Exec(INSERT_QUEUE_EVENT,
			point.Timestamp,
			point.Bucket,
			point.Key,
		)
		if err != nil {
			log.Println("Error inserting event point into queue_events: ", err)
		}
	}
}

func Push(bucket, key string) {
	QueueChannel <- QueuePoint{
		Timestamp: time.Now().UnixNano(),
		Bucket:    bucket,
		Key:       key,
	}
}

func Pop() (QueuePoint, error) {
	queueMutex.Lock()
	defer queueMutex.Unlock()

	point := QueuePoint{}
	rows, err := queueDB.Query(SELECT_FIRST_EVENT)
	if err != nil {
		return QueuePoint{}, err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&point.Timestamp, &point.Bucket, &point.Key); err != nil {
			return QueuePoint{}, err
		}
	}

	//Delete first event point from queue_events
	rows.Close()
	_, err = queueDB.Exec(DELETE_QUEUE_EVENT_BY_TIMESTAMP, point.Timestamp)
	if err != nil {
		return QueuePoint{}, err
	}

	return point, nil
}

func PopBucket(bucket string) (QueuePoint, error) {
	queueMutex.Lock()
	defer queueMutex.Unlock()

	point := QueuePoint{}
	rows, err := queueDB.Query(SELECT_FIRST_EVENT_FROM_BUCKET, bucket)
	if err != nil {
		return QueuePoint{}, err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&point.Timestamp, &point.Bucket, &point.Key); err != nil {
			return QueuePoint{}, err
		}
	}

	rows.Close()
	_, err = queueDB.Exec(DELETE_QUEUE_EVENT_BY_TIMESTAMP, point.Timestamp)
	if err != nil {
		return QueuePoint{}, err
	}

	return point, nil
}

func Peek() ([]QueuePoint, error) {
	points := []QueuePoint{}
	rows, err := queueDB.Query(SELECT_ALL_EVENTS)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var point QueuePoint
		if err := rows.Scan(&point.Timestamp, &point.Bucket, &point.Key); err != nil {
			return nil, err
		}
		points = append(points, point)
	}

	return points, nil
}

func PeekBucket(bucket string) ([]QueuePoint, error) {
	points := []QueuePoint{}
	rows, err := queueDB.Query(SELECT_ALL_EVENTS_FROM_BUCKET, bucket)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var point QueuePoint
		if err := rows.Scan(&point.Timestamp, &point.Bucket, &point.Key); err != nil {
			return nil, err
		}
		points = append(points, point)
	}

	return points, nil
}

func Remove(bucket, key string) error {
	_, err := queueDB.Exec(DELETE_QUEUE_BY_BUCKET_KEY, bucket, key)
	if err != nil {
		return err
	}
	return nil
}
