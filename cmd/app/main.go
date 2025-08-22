package main

import (
    "fmt"
    "github.com/A-Random-Person-From-Earth/go-camp/internal/config"  
    "github.com/A-Random-Person-From-Earth/go-camp/internal/server" 
    "github.com/A-Random-Person-From-Earth/go-camp/internal/db"
)

func main() {
    if err := db.Connect(); err != nil {
	fmt.Printf("Database connection failer:%v\n", err)
	return
    }
    defer db.Close()
    
    cfg, err := config.Load()
    if err != nil {
        fmt.Printf("Failed to load configuration: %v\n", err)
        return
    }
    
    
    err = server.Start(cfg)
    if err != nil {
        fmt.Printf("Server failed to start: %v\n", err)
    }
}
