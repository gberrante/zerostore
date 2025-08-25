package web

import (
	"log"
	"net/http"
	"node/queue"
	"node/setting"
	"sync"
)

func FileServer(wg *sync.WaitGroup) {
	defer wg.Done()

	router := http.NewServeMux()

	router.HandleFunc("/", MainS3Handler)

	srv := &http.Server{
		Addr:         setting.PORT,
		Handler:      router,
		ReadTimeout:  0, // No timeout for reading requests
		WriteTimeout: 0, // No timeout for writing responses
	}

	// Start server
	log.Printf("Server started at %s", setting.PORT)
	log.Fatal(srv.ListenAndServe())
}

func UIServer(wg *sync.WaitGroup) {
	defer wg.Done()

	router := http.NewServeMux()

	// Serve static files from the "dist" directory
	router.Handle("/", http.FileServer(http.Dir("dist")))

	srv := &http.Server{
		Addr:         setting.UI_PORT,
		Handler:      router,
		ReadTimeout:  0, // No timeout for reading requests
		WriteTimeout: 0, // No timeout for writing responses
	}

	// Start UI server
	log.Printf("UI Server started at %s", setting.UI_PORT)
	log.Fatal(srv.ListenAndServe())
}

func APIServer(wg *sync.WaitGroup) {
	defer wg.Done()

	router := http.NewServeMux()

	// Serve static files from the "dist" directory
	router.HandleFunc("GET /v1/queue/push", queue.QueuePush)
	router.HandleFunc("GET /v1/queue/pop", queue.QueuePop)
	router.HandleFunc("GET /v1/queue/peek", queue.QueuePeek)

	router.HandleFunc("GET /v1/health", Ping)

	srv := &http.Server{
		Addr:         setting.API_PORT,
		Handler:      router,
		ReadTimeout:  0, // No timeout for reading requests
		WriteTimeout: 0, // No timeout for writing responses
	}

	// Start API server
	log.Printf("API Server started at %s", setting.API_PORT)
	log.Fatal(srv.ListenAndServe())
}
