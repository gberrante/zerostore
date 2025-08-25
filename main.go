package main

import (
	"log"
	"node/hash"
	"node/index"
	"node/queue"
	"node/setting"
	"node/ttl"
	"node/web"
	"sync"
)

func main() {
	AsciiLogo()
	setting.Init()

	closeI, err := index.Init()
	if err != nil {
		log.Fatalf("Failed to initialize index: %s", err)
	}
	defer closeI()

	if err := hash.InitNodes(); err != nil {
		log.Fatalf("Failed to initialize hash ring: %s", err)
	}

	closeQ, err := queue.Init()
	if err != nil {
		log.Fatalf("Failed to initialize queue: %s", err)
	}
	defer closeQ()

	var wg sync.WaitGroup
	wg.Add(6)

	go index.Worker(&wg)
	go ttl.Worker(&wg)
	go queue.Worker(&wg)

	go web.FileServer(&wg)
	go web.APIServer(&wg)
	go web.UIServer(&wg)

	wg.Wait()
}

func AsciiLogo() {
	log.Println(`                                       
                                               ██         
                          ██████             █████        
                    ██████████████████     █████          
                 ██████            ████████████           
               ██████                ████████             
             █████                    ███████             
            █████                   ██████████            
           ████                   █████    ████           
           ████                 █████      ████           
          ████                █████         ████          
          ████              █████           ████          
          ████            ██████            ████          
          ████           █████              ████          
          ████         █████                ████          
          █████      █████                 ████           
           ████    █████                   ████           
            ██████████                   █████            
             ███████                    █████             
             ████████                ██████               
           ██████████████        ████████                 
          █████     ██████████████████                    
        █████             ██████                          
         ██                                    

	zeroStore by zerodata.dev
	`)
}
