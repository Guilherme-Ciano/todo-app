package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"todo-app/cmd"
	"todo-app/internal/storage"
)

var (
    version = "dev"
    buildTime = "unknown"
)

func main() {
    dbPath := "tasks.db"
    if !filepath.IsAbs(dbPath) {
        dbPath = filepath.Join(getHomeDir(), dbPath)
    }

    var s storage.Storage
    var err error
    
    s, err = storage.NewSQLiteStorage(dbPath)
    if err != nil {
        log.Printf("❌ Erro ao conectar ao banco de dados, usando fallback para arquivo: %v", err)
        
        filePath := "tasks_fallback.json"
        if !filepath.IsAbs(filePath) {
            filePath = filepath.Join(getHomeDir(), filePath)
        }
        
        s, err = storage.NewFileStorage(filePath)
        if err != nil {
            log.Fatalf("❌ Erro fatal: Não foi possível inicializar o armazenamento de arquivo. %v", err)
        }
        
        fmt.Println("✅ Usando modo de armazenamento local (fallback).")

    } else {
        fmt.Println("✅ Conectado ao banco de dados SQLite.")
    }

    defer s.Close()

    rootCmd := cmd.NewRootCmd(s, version, buildTime)
    if err := rootCmd.Execute(); err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
}

func getHomeDir() string {
    home, err := os.UserHomeDir()
    if err != nil {
        log.Fatalf("Erro ao encontrar o diretório home do usuário: %v", err)
    }
    return home
}