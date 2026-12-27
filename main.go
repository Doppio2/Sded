package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"diplom/internal/rpdsite"
	"diplom/internal/site"
	"diplom/internal/storage"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	address := flag.String("addr", "127.0.0.1:8080", "адрес HTTP-сервера")
	dbPath := flag.String("db", filepath.Join("data", "drafts.sqlite"), "файл базы черновиков")
	ollamaModel := flag.String("ollama-model", os.Getenv("RPD_OLLAMA_MODEL"), "имя установленной модели Ollama для РПД")
	ollamaURL := flag.String("ollama-url", "http://127.0.0.1:11434", "адрес сервера Ollama")
	methodics := flag.Bool("methodics", false, "запустить редактор методических указаний")
	flag.Parse()

	if err := os.MkdirAll(filepath.Dir(*dbPath), 0700); err != nil {
		return fmt.Errorf("создание каталога базы данных: %w", err)
	}
	db, err := storage.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	var handler http.Handler
	if *methodics {
		handler, err = site.New(db)
	} else {
		handler, err = rpdsite.New(db, rpdsite.Config{OllamaModel: *ollamaModel, OllamaURL: *ollamaURL})
	}
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", *address)
	if err != nil {
		return fmt.Errorf("запуск HTTP-сервера: %w", err)
	}
	server := http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Сайт доступен по адресу http://%s", listener.Addr())
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
