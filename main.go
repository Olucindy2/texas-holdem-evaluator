package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()

	// Apply middleware
	router.Use(CORSMiddleware)
	router.Use(LoggingMiddleware)

	// API Routes
	router.HandleFunc("/api/evaluate", HandlerEvaluate).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/compare", HandlerCompare).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/probability", HandlerProbability).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/health", HandlerHealth).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/hand-ranks", HandlerRankInfo).Methods("GET", "OPTIONS")

	// Serve static files (for frontend)
	router.PathPrefix("/").Handler(http.FileServer(http.Dir("./public")))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	fmt.Printf("Texas Hold'em Evaluator Server starting on http://localhost:%s\n", port)
	fmt.Println("API Documentation:")
	fmt.Println("  POST /api/evaluate - Evaluate best hand from 2 hole cards + 5 community cards")
	fmt.Println("  POST /api/compare - Compare two hands")
	fmt.Println("  POST /api/probability - Calculate winning probability with Monte Carlo simulation")
	fmt.Println("  GET /api/health - Health check")
	fmt.Println("  GET /api/hand-ranks - List all hand ranks")

	log.Fatal(http.ListenAndServe(addr, router))
}
