//package main
//
//import (
//	"encoding/json"
//	"log"
//	"net/http"
//)
//
//func runHTTP(library *Library) error {
//	mux := http.NewServeMux()
//
//	// 查看全部图书，例如 GET /books。
//	mux.HandleFunc("GET /books", func(w http.ResponseWriter, r *http.Request) {
//		w.Header().Set("Content-Type", "application/json; charset=utf-8")
//		if err := json.NewEncoder(w).Encode(library.List()); err != nil {
//			log.Printf("写入图书列表失败：%v", err)
//		}
//	})
//
//	// 查看单本图书，例如 GET /books/B001。
//	mux.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
//		id := r.PathValue("id")
//
//		book, found := library.Find(id)
//		if !found {
//			http.Error(w, "没有找到这本书", http.StatusNotFound)
//			return
//		}
//
//		w.Header().Set("Content-Type", "application/json; charset=utf-8")
//		if err := json.NewEncoder(w).Encode(book); err != nil {
//			log.Printf("写入图书 %q 失败：%v", id, err)
//		}
//	})
//
//	log.Println("服务已启动，监听 127.0.0.1:8889")
//	return http.ListenAndServe("127.0.0.1:8889", mux)
//}

package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
	"sync"
)

func runHTTP(library *Library) error {
	router := gin.Default()

	var libraryMu sync.Mutex

	router.Use(func(c *gin.Context) {
		libraryMu.Lock()
		defer libraryMu.Unlock()

		c.Next()
	})
	
	//router.GET("/books", func(c *gin.Context) {
	//	c.JSON(http.StatusOK, library.List())
	//})

	router.GET("/books/:id", func(c *gin.Context) {
		id := c.Param("id")
		book, found := library.Find(id)
		if !found {
			c.String(http.StatusNotFound, "没有找到这本书\n")
			return
		}
		c.JSON(http.StatusOK, book)
	})

	router.GET("/available-books", func(c *gin.Context) {
		// 1. 调用 Library 的哪个方法拿到可借图书？
		books := library.Available()
		// 2. 怎么把结果作为 JSON 返回？成功时用哪个状态码？
		c.JSON(http.StatusOK, books)
	})

	router.GET("/books", func(c *gin.Context) {
		q := strings.TrimSpace(c.Query("q"))
		books := library.List()

		// 1. 如果 q 为空，直接返回全部图书，然后结束处理。
		if q == "" {
			c.JSON(http.StatusOK, books)
			return
		}
		// 2. 遍历 books，把书名包含 q 的图书加入结果切片。
		matches := []Book{}
		for _, book := range books {
			if strings.Contains(book.Title, q) {
				matches = append(matches, book)
			}
		}
		// 3. 用 c.JSON 返回 200 和结果切片。
		c.JSON(http.StatusOK, matches)
	})

	router.POST("/books", func(c *gin.Context) {
		var book Book

		// 1. 用 c.ShouldBindJSON(&book) 把请求正文填进 book。 如果解析失败，返回 400，并用 return 结束处理。
		if err := c.ShouldBindJSON(&book); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请提供有效的图书 JSON"})
			return
		}
		// 2. 调用 library.Add(book)。 编号为空、书名为空或编号重复时，Add 会返回错误。
		if err := library.Add(book); err != nil {
			c.JSON(http.StatusOK, gin.H{"error": err.Error()})
			return
		}
		// 3. 添加成功后，返回 201 Created 和新图书的 JSON。
		created, _ := library.Find(book.ID)
		c.JSON(http.StatusCreated, created)
	})

	router.POST("/books/:id/borrow", func(c *gin.Context) {
		id := c.Param("id")

		if err := library.Borrow(id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.Status(http.StatusNoContent)
	})

	router.POST("/books/:id/return", func(c *gin.Context) {
		// 1. 从 /books/B002/return 里取出编号 B002。
		id := c.Param("id")

		// 2. 归还图书。图书不存在或还没借出时，Return 会返回错误。
		if err := library.Return(id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 3. 归还成功，返回 204，响应正文为空。
		c.Status(http.StatusNoContent)
	})

	router.DELETE("/books/:id", func(c *gin.Context) {
		// 1. 从 /books/B020 取出编号 B020。
		id := c.Param("id")

		// 2. 调用已有的删除方法。图书不存在或已借出时，返回 400。
		if err := library.Delete(id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 3. 删除成功，返回 204，响应正文为空。
		c.Status(http.StatusNoContent)
	})

	return router.Run(":8889")
}
