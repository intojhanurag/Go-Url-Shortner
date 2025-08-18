// internal/handlers/url_handler.go
package handlers

import (
    "net/http"
    "database/sql"
    
    "encoding/json"
    "fmt"
    "strings"
    "net"
    "url-shortner/internal/service"  
)


type URLHandler struct {
    Service *service.URLService
}




type shortenRequest struct {
    LongURL string `json:"long_url"`
}

type shortenResponse struct {
    ShortURL string `json:"short_url"`
}



var DB *sql.DB

func InitDB(db *sql.DB) {
    DB = db
}

func ShortenURL(w http.ResponseWriter, r *http.Request) {
   
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req shortenRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        //fill the request

        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }
    if req.LongURL == "" {
        http.Error(w, "Missing long_url", http.StatusBadRequest)
        return
    }

   
    shortCode, err := urlService.CreateShortURL(req.LongURL)
    if err != nil {
        http.Error(w, "DB error", http.StatusInternalServerError)
        return
    }

   
    resp := shortenResponse{
        ShortURL: fmt.Sprintf("http://%s/%s", r.Host, shortCode),
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)


    
}

func (h *URLHandler) RedirectURL(w http.ResponseWriter, r *http.Request) {
    shortCode := strings.TrimPrefix(r.URL.Path, "/")
    if shortCode == "" {
        http.Error(w, "Short code required", http.StatusBadRequest)
        return
    }

    ip, _, _ := net.SplitHostPort(r.RemoteAddr)

    longURL, err := h.Service.Redirect(shortCode, ip, "")
    if err != nil {
        if err == sql.ErrNoRows {
            http.NotFound(w, r)
            return
        }
        http.Error(w, "DB error", http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, longURL, http.StatusFound)
}

func (h *URLHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
    shortCode := r.URL.Query().Get("short_code")
    if shortCode == "" {
        http.Error(w, "short_code required", http.StatusBadRequest)
        return
    }

    count, err := h.Service.GetAnalytics(shortCode)
    if err != nil {
        http.Error(w, "DB error", http.StatusInternalServerError)
        return
    }

    resp := map[string]int{"total_clicks": count}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}
