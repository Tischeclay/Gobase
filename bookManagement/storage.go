package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// loadBooks 从 JSON 文件读取图书。
func loadBooks(path string) ([]Book, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取图书文件：%w", err)
	}

	var books []Book
	if err := json.Unmarshal(data, &books); err != nil {
		return nil, fmt.Errorf("解析图书 JSON：%w", err)
	}

	return books, nil
}

// saveBooks 将图书列表保存为格式化的 JSON 文件。
func saveBooks(path string, books []Book) error {
	data, err := json.MarshalIndent(books, "", "  ")
	if err != nil {
		return fmt.Errorf("转换图书数据为 JSON：%w", err)
	}

	// 文件末尾增加换行，方便直接查看 JSON 文件。
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入图书文件：%w", err)
	}

	return nil
}
