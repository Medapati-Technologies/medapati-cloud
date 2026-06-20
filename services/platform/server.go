package main

import (
    "encoding/json"
    "log/slog"
    "net/http"
)

func startServer(port string) {
    mux := http.NewServeMux()

    mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        json.NewEncoder(w).Encode(map[string]string{
            "status": "ok",
        })
    })

    slog.Info("server starting", "port", port)
    http.ListenAndServe(":"+port, mux)
}