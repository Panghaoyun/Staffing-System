package utils

import (
    "encoding/json"
    "net/http"
    "strconv"
)

func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, status int, message string) {
    WriteJSON(w, status, map[string]string{"error": message})
}

func GetIntParam(r *http.Request, key string, defaultValue int) int {
    val := r.URL.Query().Get(key)
    if val == "" {
        return defaultValue
    }
    i, err := strconv.Atoi(val)
    if err != nil {
        return defaultValue
    }
    return i
}

func GetStringParam(r *http.Request, key string, defaultValue string) string {
    val := r.URL.Query().Get(key)
    if val == "" {
        return defaultValue
    }
    return val
}