package service

import (
    "math/rand"
    "time"
    "url-shortner/internal/repository"
)

type URLService struct {
    URLRepo   *repository.URLRepository
    ClickRepo *repository.ClickRepository
}


func generateShortCode(n int) string {
    letters := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
    b := make([]rune, n)
    for i := range b {
        b[i] = letters[rand.Intn(len(letters))]
    }
    return string(b)
}

func (s *URLService) CreateShortURL(longURL string) (string, error) {
    rand.Seed(time.Now().UnixNano())

    var shortCode string
    for {
        shortCode = generateShortCode(6)
        exists, err := s.URLRepo.Exists(shortCode)
        if err != nil {
            return "", err
        }
        if !exists {
            break
        }
    }

    err := s.URLRepo.SaveURL(shortCode, longURL)
    if err != nil {
        return "", err
    }

    return shortCode, nil
}



func (s *URLService) Redirect(shortCode, ip, country string) (string, error) {
    urlID, longURL, err := s.URLRepo.FindByShortCode(shortCode)
    if err != nil {
        return "", err
    }


    _ = s.ClickRepo.Insert(urlID, ip, country)

    return longURL, nil
}

func (s *URLService) GetAnalytics(shortCode string) (int, error) {
    urlID, err := s.URLRepo.FindID(shortCode)
    if err != nil {
        return 0, err
    }
    return s.ClickRepo.Count(urlID)
}
