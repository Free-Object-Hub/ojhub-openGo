package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/sync/errgroup"
)

func GlobalNews(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 0 {
		page = 0
	}
	cacheKey := fmt.Sprintf("newsGlobal:%d", page)
	news := []News{}
	cached, err := RamGet(cacheKey)
	if err == nil && cached != "" {
		if err := json.Unmarshal([]byte(cached), &news); err != nil {
			log.Printf("Failed to decode cached news: %v", err)
		}
	}
	if cached == "" {
		news, err = GetGlobalNews(page)
		if err != nil {
			http.Error(w, "Error fetching news", http.StatusInternalServerError)
			log.Println(err)
			return
		}
		if data, err := json.Marshal(news); err == nil {
			_ = RamSet(cacheKey, string(data), 10*time.Second)
		}
	}
	rendered := NewsRenderListLegacy(news)
	if err := json.NewEncoder(w).Encode(rendered); err != nil {
		http.Error(w, "News data error", http.StatusInternalServerError)
	}
}

func LocalNews(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 0 {
		page = 0
	}
	gdpsId, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "Error converting gdpsId", http.StatusBadRequest)
		return
	}
	cacheKey := fmt.Sprintf("news:%d:%d", gdpsId, page)
	var news []News
	var rendered []interface{}
	cached, err := RamGet(cacheKey)
	if err == nil && cached != "" {
		if err := json.Unmarshal([]byte(cached), &rendered); err != nil {
			log.Printf("Failed to decode cached news: %v", err)
		}
	}
	if cached == "" {
		news, err = GetLocalNews(gdpsId, page)
		if err != nil {
			http.Error(w, "Error fetching news", http.StatusInternalServerError)
			log.Println(err)
			return
		}
		rendered = NewsRenderListLegacy(news)
		if data, err := json.Marshal(rendered); err == nil {
			_ = RamSet(cacheKey, string(data), 10*time.Second)
		}
	}
	log.Println(gdpsId, page, rendered)
	if err := json.NewEncoder(w).Encode(rendered); err != nil {
		http.Error(w, "News data error", http.StatusInternalServerError)
	}
}

type NewsOneResp struct {
	Gdps     map[string][]interface{} `json:"gdps"`
	Comments []interface{}            `json:"comments"`
}

func NewsGetOne(w http.ResponseWriter, r *http.Request) {
	idPre := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idPre)
	if err != nil {
		http.Error(w, "Invalid id parameter", http.StatusBadRequest)
		return
	}
	//
	var (
		news  *News
		comms []interface{}
	)
	g, _ := errgroup.WithContext(r.Context())
	g.Go(func() error {
		news, err = NEWSfetchById(id)
		if err != nil {
			log.Println(err)
			return errors.New("[\"NONE\"]")
		}
		return nil
	})
	g.Go(func() error {
		var err error
		comms, err = GetComms(3, id, 0)
		return err
	})
	if err := g.Wait(); err != nil {
		http.Error(w, err.Error(), 200)
		return
	}
	//
	jsonData := NewsOneResp{
		Gdps: map[string][]interface{}{
			"n" + strconv.Itoa(news.ID): news.NewsRenderLegacy(),
		},
		Comments: comms,
	}
	if err := json.NewEncoder(w).Encode(jsonData); err != nil {
		http.Error(w, "News data error", http.StatusInternalServerError)
	}
}
