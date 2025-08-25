package operator

import (
	"crypto/md5"
	"fmt"
	"io"
	"log"
	"node/index"
	"os"
	"path/filepath"
	"time"
)

func Add(
	fileid, basepath, subpath, fileName string,
	part io.Reader, expiration int64,
) (string, error) {

	err := os.MkdirAll(filepath.Join(basepath, subpath), 0755)
	if err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	outfile, err := os.Create(filepath.Join(basepath, subpath, fileName))
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer outfile.Close()

	bytesWritten, err := io.Copy(outfile, part)
	if err != nil {
		return "", fmt.Errorf("error saving file: %w", err)
	}

	//MD5 hash of outfile
	hash := md5.New()
	_, err = io.Copy(hash, outfile)
	if err != nil {
		return "", fmt.Errorf("failed to compute MD5 hash: %w", err)
	}

	fileHash := fmt.Sprintf("%x", hash.Sum(nil))

	log.Printf("File %s uploaded successfully, %.3f MB written", fileName, float64(bytesWritten)/(1<<20))
	index.IndexAdd(
		fileid,
		subpath,
		fileName,
		bytesWritten,
		filepath.Ext(fileName),
		time.Now().Unix(),
		expiration,
		0,
		basepath,
		fileHash,
	)

	return fileHash, nil
}
