package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func runHTTP(library *Library) error {
	mux := http.NewServeMux()

	// {id} 匹配路径中的一段，例如 /books/B001 里的 B001。
	mux.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "只支持 GET 请求", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(library.List()); err != nil {
			log.Printf("写入图书列表失败：%v", err)
		}
	})
	
	log.Println("服务已启动，监听 127.0.0.1:8889")
	return http.ListenAndServe("127.0.0.1:8889", mux)
}
