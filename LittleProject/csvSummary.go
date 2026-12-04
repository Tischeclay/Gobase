package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "用法：go run csvsummary.go 账单.csv")
		os.Exit(1)
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开文件失败：", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// 读取表头。
	header, err := reader.Read()
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取表头失败：", err)
		os.Exit(1)
	}
	if len(header) < 2 || header[0] != "category" || header[1] != "amount" {
		fmt.Fprintln(os.Stderr, "CSV 表头必须是 category,amount")
		os.Exit(1)
	}

	totals := make(map[string]float64)
	rowNumber := 1 // 表头是第 1 行
	var grandTotal float64

	for {
		record, err := reader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			fmt.Fprintf(os.Stderr, "读取第 %d 行失败：%v\n", rowNumber+1, err)
			os.Exit(1)
		}
		rowNumber++

		if len(record) < 2 {
			fmt.Fprintf(os.Stderr, "第 %d 行缺少字段\n", rowNumber)
			os.Exit(1)
		}

		category := strings.TrimSpace(record[0])
		amountText := strings.TrimSpace(record[1])
		if category == "" {
			fmt.Fprintf(os.Stderr, "第 %d 行分类不能为空\n", rowNumber)
			os.Exit(1)
		}

		amount, err := strconv.ParseFloat(amountText, 64)
		if err != nil || amount < 0 {
			fmt.Fprintf(os.Stderr, "第 %d 行金额无效：%q\n", rowNumber, amountText)
			os.Exit(1)
		}

		totals[category] += amount
		grandTotal += amount
	}

	categories := make([]string, 0, len(totals))
	for category := range totals {
		categories = append(categories, category)
	}
	sort.Strings(categories)

	fmt.Println("分类汇总：")
	for _, category := range categories {
		fmt.Printf("%-12s %.2f\n", category, totals[category])
	}
	fmt.Printf("%-12s %.2f\n", "总计", grandTotal)
}
