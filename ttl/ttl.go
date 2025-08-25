package ttl

import (
	"log"
	"node/index"
	"node/operator"
	"node/queue"
	"sync"

	"github.com/robfig/cron/v3"
)

var SELECT_EXPIRED_FILES = `SELECT fileid,filebucket,filename FROM db_index WHERE expires_at <= strftime('%s','now') AND expires_at != 0`

func QueryExpiredFiles() ([]index.IndexPoint, error) {
	rows, err := index.IndexDB.Query(SELECT_EXPIRED_FILES)
	if err != nil {
		log.Println("Query expired files error:", err)
		return nil, err
	}
	defer rows.Close()

	var expiredFiles []index.IndexPoint
	for rows.Next() {
		var point index.IndexPoint
		if err := rows.Scan(
			&point.FileID,
			&point.FileBucket,
			&point.FileName,
		); err != nil {
			log.Println("Failed to scan expired file:", err)
			continue
		}
		expiredFiles = append(expiredFiles, point)
	}

	return expiredFiles, nil
}

func DeleteExpiredFiles() {
	expiredFiles, err := QueryExpiredFiles()
	if err != nil {
		log.Println("Failed to query expired files:", err)
		return
	}

	for _, file := range expiredFiles {
		log.Println("Deleting expired file:", file.FileID)
		err := operator.Delete(file.FileID)
		if err != nil {
			log.Println("Failed to delete expired file:", err)
		}

		queue.Remove(file.FileBucket, file.FileName)
	}
}

func Worker(wg *sync.WaitGroup) {
	defer wg.Done()

	log.Println("TTL worker started. Checks performed every 24 hours at 00:00 Local Time.")
	cronJob := cron.New()
	cronJob.AddFunc("0 0 * * *", func() {
		log.Println("Running daily expired file check")
		DeleteExpiredFiles()
	})
	cronJob.Start()
}
