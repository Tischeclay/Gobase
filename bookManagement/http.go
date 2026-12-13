package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func runHTTP(library *Library) error {
	mux := http.NewServeMux()

	// {id} 匹配路径中的一段，例如 /books/B001 里的 B001。
	mux.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		book, found := library.Find(id)
		if !found {
			http.Error(w, "没有找到这本书", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(book); err != nil {
			log.Printf("写入图书 %q 的响应失败：%v", id, err)
		}
	})

	log.Println("服务已启动，监听 127.0.0.1:8889")
	return http.ListenAndServe("127.0.0.1:8889", mux)
}
